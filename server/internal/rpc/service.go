// Package rpc is the ConnectRPC layer: guest auth, loading a Soul (its Lives and Afterlives) by replay,
// calling the engine, persisting to Postgres. The engine knows nothing about this layer (ADR 0001).
package rpc

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/gen/cestlavie/v1/cestlaviev1connect"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/obs"
	"cestlavie/server/internal/store"
	"cestlavie/server/internal/store/sqlcgen"
)

type ctxKey struct{}

type principal struct {
	id    uuid.UUID
	oauth bool
}

// A Life row is a whole Soul: its action log runs through every Life and Afterlife. Its status stays
// running until a deliberate atheism dissolves the Soul.
// minDeviceToken is the shortest device token accepted (a guessable one would let anyone in); maxDeviceToken the
// longest (it is hashed as sent).
const (
	minDeviceToken = 32
	maxDeviceToken = 256
)

// maxRequestBytes caps every request body: the largest real request (a choice, a name) is a few hundred bytes.
const maxRequestBytes = 64 << 10

const (
	statusRunning   = "running"
	statusDissolved = "dissolved"
)

// Service implements LifeService.
type Service struct {
	q        *store.Queries
	c        *content.Bundle
	accounts *Accounts
	pool     *pgxpool.Pool // runs multi-step writes in one transaction; nil in tests without a database pool
	shared   sharedPages   // share pages already built (GetSharedLife)
	limiter  windowLimiter // per-address limits on the public and row-creating procedures
	version  string        // what a Soul is saved on: SoulVersion of the bundle
	souls    soulCache     // the live Souls of the last requests (ADR 0025)
}

// SoulVersion is the version a Soul is saved on: the content version plus the engine's rules fingerprint. A Soul
// saved on another one is moved by replaying its log (ADR 0018), whether the content or the engine changed.
func SoulVersion(c *content.Bundle) string {
	return c.Version + "+" + engine.RulesFingerprint()
}

// NewHandler returns the path and http.Handler of LifeService (with guest auth attached).
func NewHandler(q *store.Queries, c *content.Bundle, accounts ...*Accounts) (string, http.Handler) {
	s := &Service{q: q, c: c, limiter: windowLimiter{now: time.Now}}
	if c != nil {
		s.version = SoulVersion(c)
	}
	if len(accounts) > 0 && accounts[0] != nil {
		s.accounts, s.pool = accounts[0], accounts[0].pool
	}
	return cestlaviev1connect.NewLifeServiceHandler(s, connect.WithInterceptors(hideInternal(), rateLimit(&s.limiter), s.auth()),
		connect.WithReadMaxBytes(maxRequestBytes), connect.WithRecover(recoverPanic))
}

// hideInternal logs the cause of an Internal error and sends the client a fixed message, so database and replay
// errors do not reach the wire.
func hideInternal() connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			res, err := next(ctx, req)
			if connect.CodeOf(err) == connect.CodeInternal {
				slog.ErrorContext(ctx, "rpc internal error", "procedure", req.Spec().Procedure, "err", err)
				return nil, connect.NewError(connect.CodeInternal, errors.New("internal error"))
			}
			return res, err
		}
	})
}

// recoverPanic turns a panic in a handler (a replay that trips on changed content) into an Internal error for that
// request, logged with its value.
func recoverPanic(ctx context.Context, spec connect.Spec, _ http.Header, p any) error {
	slog.ErrorContext(ctx, "rpc panic", "procedure", spec.Procedure, "panic", p)
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}

// inTx runs f on queries bound to one transaction (rolled back when f fails), or on the plain queries when the
// service has no pool.
func (s *Service) inTx(ctx context.Context, f func(q *store.Queries) error) error {
	if s.pool == nil {
		return f(s.q)
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return f(s.q.WithTx(tx)) })
}

func hashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

func (s *Service) auth() connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			procedure := req.Spec().Procedure
			if procedure == cestlaviev1connect.LifeServiceGetSharedLifeProcedure || procedure == cestlaviev1connect.LifeServiceGetHelpLinesProcedure ||
				procedure == cestlaviev1connect.LifeServiceGetDailyLotProcedure {
				return next(ctx, req)
			}
			if s.accounts != nil {
				cookie := (&http.Request{Header: req.Header()}).CookiesNamed(sessionCookie)
				if len(cookie) == 1 {
					session, err := s.accounts.readSession(ctx, cookie[0])
					switch {
					case err == nil:
						if !readOnlyRPC(procedure) && !s.accounts.validCSRF(req.Header(), session.Csrf) {
							return nil, connect.NewError(connect.CodePermissionDenied, errors.New("invalid CSRF proof"))
						}
						return next(context.WithValue(ctx, ctxKey{}, principal{id: session.AccountID, oauth: true}), req)
					case !errors.Is(err, pgx.ErrNoRows):
						return nil, connect.NewError(connect.CodeInternal, err)
					}
				}
			}
			if procedure == cestlaviev1connect.LifeServiceCreateGuestSoulProcedure {
				return next(ctx, req)
			}
			tok, ok := strings.CutPrefix(req.Header().Get("Authorization"), "Bearer ")
			if !ok || tok == "" {
				return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("missing token"))
			}
			soul, err := s.q.GetSoulByTokenHash(ctx, hashToken(tok))
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("invalid token"))
			}
			if err != nil {
				return nil, connect.NewError(connect.CodeInternal, err)
			}
			return next(context.WithValue(ctx, ctxKey{}, principal{id: soul.ID}), req)
		}
	})
}

func readOnlyRPC(procedure string) bool {
	switch procedure {
	case cestlaviev1connect.LifeServiceGetLifeProcedure, cestlaviev1connect.LifeServiceListSoulsProcedure,
		cestlaviev1connect.LifeServiceGetChronicleProcedure, cestlaviev1connect.LifeServiceGetCycleMapProcedure,
		cestlaviev1connect.LifeServiceGetCohortProcedure, cestlaviev1connect.LifeServiceGetCohortPrivacyProcedure:
		return true
	default:
		return false
	}
}

func accountOf(ctx context.Context) principal { return ctx.Value(ctxKey{}).(principal) }
func soulID(ctx context.Context) uuid.UUID    { return accountOf(ctx).id }

func (s *Service) CreateGuestSoul(ctx context.Context, msg *connect.Request[pb.CreateGuestSoulRequest]) (*connect.Response[pb.CreateGuestSoulResponse], error) {
	tok := msg.Msg.DeviceToken // the device's own token: the same one always reaches the same account
	if tok != "" && (len(tok) < minDeviceToken || len(tok) > maxDeviceToken) {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("device_token must hold 32 to 256 bytes"))
	}
	if tok == "" {
		var raw [32]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
		tok = hex.EncodeToString(raw[:])
	}
	soul, err := s.q.GetOrCreateSoul(ctx, hashToken(tok))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("retired guest token"))
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&pb.CreateGuestSoulResponse{SoulId: soul.ID.String(), Token: tok}), nil
}

func (s *Service) StartLife(ctx context.Context, msg *connect.Request[pb.StartLifeRequest]) (*connect.Response[pb.StartLifeResponse], error) {
	req := msg.Msg
	if req.BirthYear != 0 && int(req.BirthYear) > s.c.World.LastBirth { // a new Life is never born after the present (ADR 0026)
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("birth year %d is after %d", req.BirthYear, s.c.World.LastBirth))
	}
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	seed := int64(binary.BigEndian.Uint64(raw[:]) >> 1) // 63 bits, non-negative
	kin, err := s.kinOf(ctx, store.Life{})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if req.DailyLot {
		return s.startLot(ctx, req, kin)
	}
	return s.startLife(ctx, seed, engine.Birth{Year: int(req.BirthYear), Territory: req.Territory, Country: req.Country, Name: strings.TrimSpace(req.Name)}, req.Gentle, req.Imprint, kin...)
}

func (s *Service) startLife(ctx context.Context, seed int64, birth engine.Birth, gentle bool, imprint string, kin ...engine.Kin) (*connect.Response[pb.StartLifeResponse], error) {
	var res *connect.Response[pb.StartLifeResponse]
	err := s.inTx(ctx, func(q *store.Queries) error {
		if err := s.lockAccount(ctx, q); err != nil {
			return err
		}
		if err := roomForSoul(ctx, q); err != nil { // at most MaxRunningSouls playable Souls per account
			return err
		}
		var err error
		res, err = s.startLifeChecked(ctx, q, seed, birth, gentle, imprint, kin...)
		return err
	})
	return res, err
}

// lockAccount locks the account row for the rest of the transaction, so the running-Soul count read after it cannot
// change under it.
func (s *Service) lockAccount(ctx context.Context, q *store.Queries) error {
	if s.pool == nil {
		return nil // no transaction to hold the lock
	}
	_, err := q.LockAccount(ctx, soulID(ctx))
	if errors.Is(err, pgx.ErrNoRows) {
		return connect.NewError(connect.CodeUnauthenticated, errors.New("inactive account"))
	}
	if err != nil {
		return connect.NewError(connect.CodeInternal, err)
	}
	return nil
}

// startLifeChecked starts a Soul once the caller has made room for it.
func (s *Service) startLifeChecked(ctx context.Context, q *store.Queries, seed int64, birth engine.Birth, gentle bool, imprint string, kin ...engine.Kin) (*connect.Response[pb.StartLifeResponse], error) {
	sl, err := engine.StartSoul(s.c, uint64(seed), birth)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	o := sl.Life().Origin()
	account := accountOf(ctx)
	choices := []string{}
	if gentle { // "Bớt cảnh nặng" is a recorded input: the log's first entry, so every replay draws the same Life
		sl.SetGentle(true)
		choices = append(choices, engine.BirthGentleAction(true))
	}
	if imprint != "" { // a starting Imprint from the Imprint Book (ADR 0022): one the account has met
		met, err := q.ListAccountImprints(ctx, account.id)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
		if !slices.Contains(met, imprint) {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("the account has not met that Imprint"))
		}
		if err := sl.SetBirthImprint(imprint); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		choices = append(choices, engine.BirthImprintAction(imprint))
	}
	if len(kin) > 0 {
		sl.SetKin(kin)
		choices = append(choices, engine.BirthKinAction(kin))
	}
	row, err := q.CreateLife(ctx, store.CreateLifeParams{
		SoulID: account.id, Oauth: account.oauth, Seed: seed, BirthYear: int32(o.Year), Territory: o.Territory, ContentVersion: s.version, FirstLifeName: birth.Name,
		Choices: choices,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("inactive account"))
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	obs.SoulsCreated.Inc()
	return connect.NewResponse(&pb.StartLifeResponse{Life: view(row, sl)}), nil
}

func (s *Service) GetLife(ctx context.Context, msg *connect.Request[pb.GetLifeRequest]) (*connect.Response[pb.GetLifeResponse], error) {
	req := msg.Msg
	row, sl, err := s.load(ctx, req.LifeId)
	if err != nil {
		return nil, err
	}
	taken := sl.TakenChoices()
	played := sl.PlayedYears() // before the extra Advance below: the client's Advance returns those years
	if sl.Stage() == engine.StageLife {
		// A batch that ended in death may have reached Judgment without logging a choice.
		var saved struct {
			Stage engine.Stage `json:"stage"`
		}
		if json.Unmarshal(row.Snapshot, &saved) == nil && saved.Stage == engine.StageJudgment {
			sl.Advance()
		}
	}
	life := view(row, sl)
	life.WorldChangedYear = worldChangedYear(row.Snapshot)
	if r := life.Residence; r != nil && sl.Stage() == engine.StageLife {
		// A reopened feed starts at the replay position and needs that year's context.
		year := life.Year
		if life.GetInvestments().GetPending() != nil {
			year = life.GetMoney().GetYear()
		}
		addHistoryNotes(r, sl.Content().HistoryNotes(r.Territory, int(year)))
	}
	out := &pb.GetLifeResponse{Life: life}
	for _, y := range played {
		out.Years = append(out.Years, yearPB(sl, y))
	}
	for _, c := range taken {
		t := &pb.ChoiceTaken{AfterYears: int32(c.After), Afterlife: c.Afterlife, DecisionTitle: c.Title, ChoiceLabel: c.Label, Kind: c.Kind}
		if c.HasAge {
			t.Age = proto.Int32(int32(c.Age))
		}
		for _, e := range c.Outcome {
			t.Outcome = append(t.Outcome, entryPB(e))
		}
		out.Choices = append(out.Choices, t)
	}
	return connect.NewResponse(out), nil
}

// Advance plays the Soul on to the next decision: an event card, the end of a Life, the Rebirth Gate or
// the second death. An Afterlife stretch without a card is capped, so the client asks again when it
// has played the years and the response has no decision.
func (s *Service) Advance(ctx context.Context, msg *connect.Request[pb.AdvanceRequest]) (*connect.Response[pb.AdvanceResponse], error) {
	req := msg.Msg
	row, err := s.loadRow(ctx, req.LifeId)
	if err != nil {
		return nil, err
	}
	replayRow := row
	recoverBatch := false
	choiceCount := len(row.Choices)
	if req.DecisionNo != nil {
		cursor := int(req.GetDecisionNo())
		if cursor != choiceCount {
			if cursor < 0 || cursor > choiceCount || !isAdvanceBatch(row.Choices[cursor:]) {
				return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("stale decision_no"))
			}
			// Reproduce a committed batch with its recorded Kin and original cursor.
			recoverBatch = true
			if row.Choices[choiceCount-1] == engine.AdvanceAction {
				replayRow.Choices = row.Choices[:choiceCount-1]
			}
		}
	}
	sl, err := s.replayLive(replayRow, "")
	if err != nil {
		return nil, err
	}
	var actions []string
	if !recoverBatch && (choiceCount == 0 || !engine.IsKinUpdate(row.Choices[choiceCount-1])) {
		actions, err = s.prepareKinForAdvance(ctx, row, sl)
		if err != nil {
			return nil, err
		}
	}
	var notices []*pb.ImprintNotice
	years := sl.AdvanceWithSpending()
	if !recoverBatch {
		if len(years) == 0 {
			actions = nil
		} else if sl.Stage() == engine.StageAfterlife && sl.Pending() == nil {
			// The stretch hit its cap without a decision. Log it so the next Advance continues.
			actions = append(actions, engine.AdvanceAction)
		}
		if len(actions) > 0 {
			if notices, err = s.appendChoices(ctx, &row, sl, actions); err != nil {
				return nil, err
			}
		} else if err := s.saveProgress(ctx, row, sl); err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		} else if notices, err = s.recordBook(ctx, row.SoulID, sl); err != nil { // a Life that ended earns its Imprints here
			return nil, connect.NewError(connect.CodeInternal, err)
		}
	}
	if err := s.closeIfEnded(ctx, &row, sl); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if !recoverBatch {
		s.souls.put(row, s.version, sl, false)
	}
	out := &pb.AdvanceResponse{Life: view(row, sl)}
	out.Life.Notices = notices
	for _, y := range years {
		out.Years = append(out.Years, yearPB(sl, y))
	}
	return connect.NewResponse(out), nil
}

func isAdvanceBatch(actions []string) bool {
	if len(actions) > 0 && engine.IsKinUpdate(actions[0]) {
		actions = actions[1:]
		if len(actions) == 0 {
			return true
		}
	}
	return len(actions) == 1 && actions[0] == engine.AdvanceAction
}

// Choose answers the pending decision: an event card, the Judgment scene, a Rebirth Gate option (or
// "stay") or the Imprint to drop.
func (s *Service) Choose(ctx context.Context, msg *connect.Request[pb.ChooseRequest]) (*connect.Response[pb.ChooseResponse], error) {
	req := msg.Msg
	row, err := s.loadRow(ctx, req.LifeId)
	if err != nil {
		return nil, err
	}
	if int(req.DecisionNo) != len(row.Choices) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("stale decision_no"))
	}
	if row.Status != statusRunning {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("the Soul is closed"))
	}
	sl, err := s.replayLive(row, req.ChoiceId)
	if err != nil {
		return nil, err
	}
	var actions []string
	if sl.Stage() == engine.StageJudgment && req.ChoiceId == engine.ChoiceContinue {
		// The Soul is about to meet its own other Souls: record what it may know of them.
		kin, err := s.kinOf(ctx, row)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
		actions = append(actions, engine.KinAction(kin))
		sl.SetKin(kin)
	}
	if req.Gentle != nil && req.GetGentle() != sl.Gentle() {
		// The player changed the setting: log it just before the answer, which makes it current for the years after.
		actions = append(actions, engine.GentleAction(req.GetGentle()))
		sl.ChangeGentle(req.GetGentle())
	}
	// A Gate that waited may offer a lineage whose Soul has closed since: the Kin is re-read before the lineage is
	// taken (ADR 0019).
	var gateKin []string
	if sl.Stage() == engine.StageGate && req.ChoiceId == content.LineageGateID {
		if gateKin, err = s.prepareKinForAdvance(ctx, row, sl); err != nil {
			return nil, err
		}
		actions = append(actions, gateKin...)
	}
	residenceBefore := sl.Life().Residence().Territory
	entry := sl.LogEntry(req.ChoiceId) // the answer with its card (ADR 0024)
	entries, err := sl.Choose(req.ChoiceId)
	if err != nil {
		if len(gateKin) > 0 { // the lineage is gone: keep the refreshed Gate, so the next view no longer offers it
			if _, aerr := s.appendChoices(ctx, &row, sl, gateKin); aerr != nil {
				return nil, aerr
			}
			return nil, connect.NewError(connect.CodeFailedPrecondition, err)
		}
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	notices, err := s.appendChoices(ctx, &row, sl, append(actions, entry))
	if err != nil {
		return nil, err
	}
	if err := s.closeIfEnded(ctx, &row, sl); err != nil { // Dissolution ends the Soul into the Chronicle
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	s.souls.put(row, s.version, sl, true)
	out := &pb.ChooseResponse{Life: view(row, sl)}
	out.Life.Notices = notices
	if r := out.Life.Residence; r != nil && r.Territory != residenceBefore {
		l := sl.Life()
		addHistoryNotes(r, l.NewHistoryNotes(l.Residence(), l.Money().Year))
	}
	for _, e := range entries {
		out.Outcome = append(out.Outcome, entryPB(e))
	}
	return connect.NewResponse(out), nil
}

// SetPursuit changes the Pursuit (or the Realm Pursuit in the Afterlife) while the client clock runs: the
// action is logged with the choices, and the stretch after at_year is re-simulated for the client to
// play instead.
func (s *Service) SetPursuit(ctx context.Context, msg *connect.Request[pb.SetPursuitRequest]) (*connect.Response[pb.SetPursuitResponse], error) {
	req := msg.Msg
	row, sl, err := s.loadLive(ctx, req.LifeId)
	if err != nil {
		return nil, err
	}
	if int(req.DecisionNo) != len(row.Choices) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("stale decision_no"))
	}
	if row.Status != statusRunning {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("the Soul is closed"))
	}
	if err := sl.SetPursuit(int(req.AtYear), req.Main, req.Secondary); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	action := engine.PursuitAction(int(req.AtYear), req.Main, req.Secondary)
	kinActions, err := s.prepareKinForAdvance(ctx, row, sl)
	if err != nil {
		return nil, err
	}
	years := sl.AdvanceWithSpending()
	notices, err := s.appendChoices(ctx, &row, sl, append([]string{action}, kinActions...))
	if err != nil {
		return nil, err
	}
	if err := s.closeIfEnded(ctx, &row, sl); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	s.souls.put(row, s.version, sl, false)
	out := &pb.SetPursuitResponse{Life: view(row, sl)}
	out.Life.Notices = notices
	for _, y := range years {
		out.Years = append(out.Years, yearPB(sl, y))
	}
	return connect.NewResponse(out), nil
}

// ActOnWork logs a dated Life action and returns the replacement stretch for the client clock.
func (s *Service) ActOnWork(ctx context.Context, msg *connect.Request[pb.ActOnWorkRequest]) (*connect.Response[pb.ActOnWorkResponse], error) {
	req := msg.Msg
	row, sl, err := s.loadLive(ctx, req.LifeId)
	if err != nil {
		return nil, err
	}
	if int(req.DecisionNo) != len(row.Choices) || row.Status != statusRunning {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("stale decision_no or closed Soul"))
	}
	at := int(req.AtYear)
	var action string
	var entries []engine.Entry
	if req.Action == "focus" {
		action = engine.FocusAction(at, req.Target)
		err = sl.SetFocus(at, req.Target)
	} else {
		action = engine.WorkAction(at, req.Action, req.Target)
		entries, err = sl.ApplyWorkAction(action)
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	kinActions, err := s.prepareKinForAdvance(ctx, row, sl)
	if err != nil {
		return nil, err
	}
	years := sl.AdvanceWithSpending()
	notices, err := s.appendChoices(ctx, &row, sl, append([]string{action}, kinActions...))
	if err != nil {
		return nil, err
	}
	s.souls.put(row, s.version, sl, false)
	out := &pb.ActOnWorkResponse{Life: view(row, sl)}
	out.Life.Notices = notices
	for _, y := range years {
		out.Years = append(out.Years, yearPB(sl, y))
	}
	for _, e := range entries {
		out.Outcome = append(out.Outcome, entryPB(e))
	}
	return connect.NewResponse(out), nil
}

// load reads the Life row (of the right Soul) and rebuilds the engine by replay.
func (s *Service) load(ctx context.Context, id string) (store.Life, *engine.Soul, error) {
	row, err := s.loadRow(ctx, id)
	if err != nil {
		return store.Life{}, nil, err
	}
	sl, err := s.replay(row, "")
	return row, sl, err
}

func (s *Service) loadRow(ctx context.Context, id string) (store.Life, error) {
	row, err := s.ownedRow(ctx, id)
	if err != nil {
		return store.Life{}, err
	}
	if row, err = s.migrate(ctx, row); err != nil { // also writes the cards into an older log (ADR 0024)
		return store.Life{}, err
	}
	if row.ContentVersion != s.version {
		return store.Life{}, connect.NewError(connect.CodeFailedPrecondition, errUnreproducible)
	}
	return row, nil
}

func (s *Service) ownedRow(ctx context.Context, id string) (store.Life, error) {
	lid, err := uuid.Parse(id)
	if err != nil {
		return store.Life{}, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid life_id"))
	}
	row, err := s.q.GetLife(ctx, store.GetLifeParams{ID: lid, SoulID: soulID(ctx)})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Life{}, connect.NewError(connect.CodeNotFound, errors.New("no such Life"))
	} else if err != nil {
		return store.Life{}, connect.NewError(connect.CodeInternal, err)
	}
	return row, nil
}

// loadLive is load for a request that plays the Soul on and saves it: the Soul may come from the cache (ADR 0025).
func (s *Service) loadLive(ctx context.Context, id string) (store.Life, *engine.Soul, error) {
	row, err := s.loadRow(ctx, id)
	if err != nil {
		return store.Life{}, nil, err
	}
	sl, err := s.replayLive(row, "")
	return row, sl, err
}

// replayLive is replay through the Soul cache: the Soul the last request on this row ended with, when it is the state
// the replay would build (soulCache.take), else a replay. The caller puts the Soul back once its request succeeded.
func (s *Service) replayLive(row store.Life, choice string) (*engine.Soul, error) {
	if sl := s.souls.take(row, s.version, choice); sl != nil {
		obs.SoulCache.Inc("hit")
		if verifySoulCache() {
			fresh, err := s.replay(row, choice)
			if err != nil {
				return nil, err
			}
			checkCached(row, sl, fresh)
		}
		return sl, nil
	}
	obs.SoulCache.Inc("miss")
	return s.replay(row, choice)
}

func (s *Service) replay(row store.Life, choice string) (*engine.Soul, error) {
	sl, err := engine.ReplaySoulBeforeChoice(s.c, uint64(row.Seed), engine.Birth{
		Year: int(row.BirthYear), Territory: row.Territory, Name: row.FirstLifeName,
	}, row.Choices, choice)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return sl, nil
}

func (s *Service) saveProgress(ctx context.Context, row store.Life, sl *engine.Soul) error {
	return s.q.SaveProgress(ctx, store.SaveProgressParams{
		ID: row.ID, Status: row.Status, Snapshot: snapshot(sl), ActionCount: int32(len(row.Choices)),
	})
}

// appendChoices saves the actions and the Soul's snapshot, and records the account's Imprint Book: it returns the
// notices of what the account met for the first time (ADR 0030).
func (s *Service) appendChoices(ctx context.Context, row *store.Life, sl *engine.Soul, actions []string) ([]*pb.ImprintNotice, error) {
	cursor, state := int32(len(row.Choices)), snapshot(sl)
	var n int64
	var err error
	if len(actions) == 1 {
		n, err = s.q.AppendChoice(ctx, store.AppendChoiceParams{
			ID: row.ID, Column2: actions[0], Column3: cursor, Snapshot: state,
		})
	} else {
		n, err = s.q.AppendChoices(ctx, sqlcgen.AppendChoicesParams{
			ID: row.ID, Actions: actions, ActionCount: cursor, Snapshot: state,
		})
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if n == 0 {
		return nil, connect.NewError(connect.CodeAborted, errors.New("duplicate action or the Soul changed"))
	}
	row.Choices = append(row.Choices, actions...)
	notices, err := s.recordBook(ctx, row.SoulID, sl)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return notices, nil
}

func snapshot(sl *engine.Soul) []byte {
	l := sl.Life()
	o := l.Origin()
	b, _ := json.Marshal(map[string]any{
		"stage": sl.Stage(), "life_status": l.Status(), "lives": sl.Lives(), "lineage": sl.Lineage(), "name": l.Identity().Name,
		"birth_year": o.Year, "territory_name": l.Territory().NameAt(o.Year),
		"year": l.Year(), "age": l.Age(), "stats": l.Stats(), "skills": l.Skills(), "facts": l.Facts(),
		"cycle": soulVisits(sl), // the Cycle map reads it (cyclemap.go)
	})
	return b
}

func view(row store.Life, sl *engine.Soul) *pb.LifeView {
	l := sl.Life()
	st := pb.LifeStatus_LIFE_STATUS_RUNNING
	switch sl.Stage() {
	case engine.StageJudgment:
		st = pb.LifeStatus_LIFE_STATUS_DEAD
	case engine.StageDissolved:
		st = pb.LifeStatus_LIFE_STATUS_DISSOLVED
	case engine.StageAbiding:
		st = pb.LifeStatus_LIFE_STATUS_ABIDED
	}
	o := l.Origin()
	t := l.Territory()
	main, second := l.Pursuit()
	v := &pb.LifeView{
		LifeId: row.ID.String(), BirthYear: int32(o.Year), Gentle: sl.Gentle(),
		BirthLifeExpectancy: t.At(o.Year).E0, LifeHappiness: l.LifeHappiness(),
		CohortSurvival: t.CohortSurvival(o.Year),
		Territory:      o.Territory, TerritoryName: t.NameAt(o.Year), PolityName: t.PolityAt(o.Year).NameVI,
		Standing: o.Standing, Faith: l.Faith(), IncomeFifth: int32(o.IncomeFifth),
		Year: int32(l.Year()), Age: int32(l.Age()), Stats: statsPB(l.Stats()),
		Status: st, DecisionNo: int32(len(row.Choices)), ContentVersion: row.ContentVersion,
		Skills: skillsPB(l.Skills()), PursuitMain: main, PursuitSecondary: second, Figures: figuresPB(l.Figures()),
		Stage: string(sl.Stage()), LivesLived: int32(sl.Lives()), Memory: int32(sl.Memory()),
		Kalpa: int32(sl.Kalpa()), Scenarios: scenarioNames(sl.Content(), l.Scenarios()),
		Identity:    identityPB(l.Identity()),
		Money:       moneyPB(l.Money()),
		Facts:       factsPB(l.Facts()),
		KeptMoments: keptMomentsPB(row.Moments), FocusYears: focusYearsPB(l.FocusYears()),
	}
	v.LotDay = row.LotDay.String
	if births := t.At(o.Year).Births; births > 0 {
		v.BirthOneIn = int32(math.Round(sl.Content().WorldBirths.At(o.Year) / births))
	}
	karma, forgotten := l.KarmaLines()
	v.KarmaForgotten = int32(forgotten)
	for _, k := range karma {
		v.Karma = append(v.Karma, &pb.KarmaLine{Kind: k.Kind, Text: k.Text, Past: k.Past})
	}
	if sl.Stage() == engine.StageLife {
		v.Residence = residencePB(sl.Content(), l.Residence(), l.Money().Year)
		investments := l.Investments()
		v.Investments = investmentsPB(investments, l.Money().NominalFactor)
		v.Work = workPB(l.Work())
		jobs, credentials := l.WorkOptions()
		v.Occupations = jobOffersPB(jobs)
		v.CredentialCatalogue = credentialsPB(credentials)
	}
	if sl.Stage() == engine.StageJudgment {
		v.DeathLine = l.DeathLine()
		v.Residence = residencePB(sl.Content(), l.Residence(), l.Year())
	}
	if sl.Stage() != engine.StageLife { // the passport keeps the last Life's job and schooling, with nothing to act on
		w := l.Work()
		w.Offers, w.FocusOptions, w.Searched = nil, nil, false
		v.Work = workPB(w)
	}
	if id := sl.Arriving(); id != "" {
		im := sl.Content().Afterlife.Imprint(id)
		v.ArrivingImprint = &pb.ImprintView{Id: im.ID, Name: im.Name, Text: im.Text, Kind: im.Kind, Rarity: im.Rarity, Left: int32(im.Lives)}
	}
	pursuits := l.Pursuits()
	if a := sl.Afterlife(); a != nil {
		pursuits = a.Pursuits()
		v.PursuitMain, v.PursuitSecondary = a.Pursuit()
		v.Figures = figuresPB(a.Figures())
		v.Living, v.Starving, v.Heirs = figuresPB(a.Living()), a.Starving(), int32(a.Heirs())
		if v.Starving {
			v.StarvingText = a.StarvingText()
		}
		v.Year, v.Age = int32(a.Year()), int32(a.Year())
		v.Realm = &pb.RealmView{Id: a.Realm().ID, Name: a.Realm().Name, Cosmology: a.Cosmology().ID}
		for id, val := range a.Stats() {
			v.Realm.Stats = append(v.Realm.Stats, &pb.RealmStat{Id: id, Name: realmStatName(sl, a, id), Value: int32(val)})
		}
		sort.Slice(v.Realm.Stats, func(i, j int) bool { return v.Realm.Stats[i].Id < v.Realm.Stats[j].Id })
		if r := a.Role(); r != nil {
			v.Role = &pb.RoleView{
				Id: r.ID, Name: r.Name, Rank: r.Rank, RankName: r.RankName, RankNo: int32(r.RankNo), Ranks: int32(r.Ranks),
				Reigning: r.Reigning, Travel: r.Travel,
			}
		}
		for _, q := range a.Quests() {
			v.Quests = append(v.Quests, &pb.QuestLogEntry{Id: q.ID, Name: q.Name, State: q.State, Played: q.Played, Current: q.Current})
		}
	}
	for _, p := range pursuits {
		v.Pursuits = append(v.Pursuits, &pb.PursuitInfo{
			Id: p.ID, Name: p.Name, MinAge: int32(p.MinAge), MaxAge: int32(p.MaxAge), Available: p.Available,
			Summary: p.Summary, Matters: p.Matters, Group: p.Group, LockedReason: p.LockedReason,
		})
	}
	for _, d := range l.Deeds() {
		v.Deeds = append(v.Deeds, deedPB(d))
	}
	if m := sl.AfterlifeMoney(); m.CurrencyID != "" {
		v.AfterlifeMoney = &pb.AfterlifeMoney{
			CurrencyId: m.CurrencyID, Name: m.Name, Issuer: m.Issuer, Denominations: m.Denominations, Balance: m.Balance,
		}
	}
	v.AfterlifeSpending = spendingPB(sl.AfterlifeMoneyOptions())
	for _, d := range sl.AfterlifeDeeds() {
		v.AfterlifeDeeds = append(v.AfterlifeDeeds, deedPB(d))
	}
	if lg := l.Legacy(); lg != nil {
		v.Legacy = &pb.Legacy{
			Wealth: int32(lg.Wealth), Power: int32(lg.Power), Longevity: int32(lg.Longevity),
			Happiness: int32(lg.Happiness), Lineage: int32(lg.Lineage), HistoricalMark: int32(lg.HistoricalMark),
		}
	}
	if jd := sl.Verdict(); jd != nil {
		v.Judgment = &pb.Judgment{Faith: jd.Faith, Dissolution: jd.Dissolution, Realm: jd.Realm, Text: jd.Text}
		if r := sl.Content().Afterlife.Realm(jd.Realm); r != nil {
			v.Judgment.RealmName = r.Name
		}
	}
	if g := sl.Gate(); g != nil {
		v.Gate = &pb.GateView{Forced: g.Forced, Grade: g.Grade}
		for _, op := range g.Options {
			v.Gate.Options = append(v.Gate.Options, &pb.GateOption{Id: op.ID, Label: op.Label, CostText: op.CostText})
		}
	}
	for _, h := range sl.Imprints() {
		im := sl.Content().Afterlife.Imprint(h.ID)
		v.Imprints = append(v.Imprints, &pb.ImprintView{Id: im.ID, Name: im.Name, Text: im.Text, Kind: im.Kind, Rarity: im.Rarity, Left: int32(h.Left),
			Effects: imprintEffects(sl.Content(), im), From: h.From, LifeNo: int32(h.Life), Earned: h.Earned})
	}
	for _, id := range sl.PendingImprints() { // earned, acting from the next Life (ADR 0030)
		im := sl.Content().Afterlife.Imprint(id)
		v.PendingImprints = append(v.PendingImprints, &pb.ImprintView{Id: im.ID, Name: im.Name, Text: im.Text, Kind: im.Kind, Rarity: im.Rarity,
			Left: int32(im.Lives), Effects: imprintEffects(sl.Content(), im), LifeNo: int32(sl.Lives()), Earned: true})
	}
	switch sl.Stage() { // the scenes between stages are answered with Choose; event cards come with the years
	case engine.StageJudgment, engine.StageGate, engine.StagePotion, engine.StageImprint, engine.StageEnd, engine.StageKalpa:
		v.Pending = decisionPB(sl.Pending(), sl.Content().Afterlife, 0)
	}
	return v
}

// realmStatName is the display name of a Cosmology stat; the shared memory stat has its own.
func realmStatName(sl *engine.Soul, a *engine.Afterlife, id string) string {
	if id == content.StatMemory {
		return sl.Content().Afterlife.Memory.Name
	}
	if id == content.StatVeneration {
		return sl.Content().Afterlife.Cycle.Veneration.Name
	}
	for _, st := range a.Cosmology().Stats {
		if st.ID == id {
			return st.Name
		}
	}
	return id
}

func identityPB(id engine.Identity) *pb.Identity {
	if id.Name == "" {
		return nil
	}
	return &pb.Identity{Name: id.Name, Sex: id.Sex, Temperament: id.Temperament, Gifts: id.Gifts,
		NativeName: id.BirthName.Native, Pinyin: id.BirthName.Pinyin}
}

func skillsPB(m map[string]int) map[string]int32 {
	out := make(map[string]int32, len(m))
	for k, v := range m {
		out[k] = int32(v)
	}
	return out
}

func figuresPB(fs []engine.Figure) []*pb.Figure {
	var out []*pb.Figure
	for _, f := range fs {
		figure := &pb.Figure{
			Id: int32(f.ID), Name: f.Name, Role: f.Role, Age: int32(f.Age), Alive: f.Alive,
			Attachment: int32(f.Attachment), Loyalty: int32(f.Loyalty), Blessing: int32(f.Blessing), Generation: int32(f.Generation),
			Wealth: int32(f.Wealth), Money: f.Money, InheritedMoney: f.InheritedMoney, Apart: f.Apart,
			Twin: f.Twin, Estranged: f.Estranged, BestFriend: f.BestOf != "",
			Sex: f.Sex, KinLabel: f.KinLabel, Work: f.WorkLabel, Ill: f.Alive && f.IllUntil > 0,
		}
		for _, business := range f.InheritedBusinesses {
			figure.InheritedBusinesses = append(figure.InheritedBusinesses, businessPB(business, 0))
		}
		out = append(out, figure)
	}
	return out
}

func factsPB(fs []engine.FactView) []*pb.LifeFact {
	var out []*pb.LifeFact
	for _, f := range fs {
		out = append(out, &pb.LifeFact{Id: f.ID, Label: f.Label, Value: f.Value})
	}
	return out
}

func statsPB(s engine.Stats) *pb.Stats {
	return &pb.Stats{
		Health: int32(s.Health), Happiness: int32(s.Happiness), Relations: int32(s.Relations), Knowledge: int32(s.Knowledge),
		Wealth: int32(s.Wealth), Power: int32(s.Power), Renown: int32(s.Renown), Heat: int32(s.Heat), Underworld: int32(s.Underworld),
		Devotion: int32(s.Devotion),
	}
}

func deedPB(d engine.Deed) *pb.Deed {
	return &pb.Deed{Year: int32(d.Year), Age: int32(d.Age), Kind: d.Kind, EventId: d.EventID}
}

func entryPB(e engine.Entry) *pb.Entry {
	out := &pb.Entry{
		EventId: e.EventID, Title: e.Title, Text: e.Text, Explanation: e.Explanation,
		MoneyChange: e.MoneyChange, AfterlifeMoneyChange: e.AfterlifeMoneyChange,
		Kind: e.Kind, Tone: e.Tone, Source: e.Source, Pursuit: e.Pursuit, Heavy: e.Heavy,
	}
	if out.Kind == "" {
		out.Kind = engine.KindEvent
	}
	if out.Tone == "" {
		out.Tone = content.TonePlain
	}
	if c := e.Conversion; c != nil {
		out.Conversion = &pb.CurrencyConversion{From: c.From, To: c.To, Rate: c.Rate,
			RealNetWorth: c.RealNetWorth, OldNominal: c.OldNominal, NewNominal: c.NewNominal}
		if q := c.SavingsDepositQuote; q != nil {
			out.Conversion.SavingsDepositQuote = nominalConversionPB(*q)
		}
		for _, q := range c.HoldingQuotes {
			out.Conversion.HoldingQuotes = append(out.Conversion.HoldingQuotes, nominalConversionPB(q))
		}
	}
	for _, ef := range e.Effects {
		out.Effects = append(out.Effects, &pb.Effect{Stat: ef.Stat, Delta: int32(ef.Delta)})
	}
	return out
}

func nominalConversionPB(q engine.NominalConversion) *pb.NominalConversion {
	out := &pb.NominalConversion{OldNominal: q.OldNominal, NewNominal: q.NewNominal, Holding: q.Holding}
	for _, band := range q.Bands {
		out.Bands = append(out.Bands, &pb.CurrencyRateBand{UpTo: band.UpTo, Rate: band.Rate})
	}
	return out
}

func yearPB(sl *engine.Soul, y engine.Year) *pb.Year {
	out := &pb.Year{
		Year: int32(y.Year), Age: int32(y.Age), Died: y.Died, DeathCause: y.DeathCause, Stats: statsPB(y.Stats),
		Skills: skillsPB(y.Skills), Figures: figuresPB(y.Figures), Living: figuresPB(y.Living), OpenPursuits: y.Open,
		RealmStats: skillsPB(y.Realm), RealmId: y.RealmID, Picture: picturePB(y.Picture, sl.Content().Afterlife),
		Money: moneyPB(y.Money), AfterlifeMoney: y.AfterlifeMoney, AfterlifeSpending: spendingPB(y.AfterlifeSpending),
		Residence: residencePB(sl.Content(), y.Residence, y.Year),
		Facts:     factsPB(y.Facts), FactsChanged: y.FactsChanged, Major: y.Major, MajorKind: y.MajorKind,
	}
	if out.Residence != nil {
		addHistoryNotes(out.Residence, sl.Life().NewHistoryNotes(y.Residence, y.Year))
	}
	if income := y.AfterlifeIncome; income != (engine.AfterlifeIncome{}) {
		out.AfterlifeIncome = &pb.AfterlifeIncome{Offerings: income.Offerings, Role: income.Role, Pursuit: income.Pursuit}
	}
	for _, e := range y.Entries {
		out.Entries = append(out.Entries, entryPB(e))
	}
	if y.Money.CurrencyID != "" {
		out.Work = workPB(y.Work)
	}
	if y.Investments != nil {
		out.Investments = investmentsPB(*y.Investments, y.Money.NominalFactor)
	}
	out.Decision = decisionPB(y.Decision, sl.Content().Afterlife, y.Money.NominalFactor)
	return out
}

func residencePB(c *content.Bundle, r engine.Residence, year int) *pb.Residence {
	territory := c.World.Territory(r.Territory)
	if territory == nil {
		return nil
	}
	at := territory.At(year)
	source := at.FactSources
	facts := &pb.TerritoryFacts{
		Year:           int32(year),
		Population:     &pb.SourcedNumber{Value: at.Pop, SourceId: source.Population},
		LifeExpectancy: &pb.SourcedNumber{Value: at.E0, SourceId: source.LifeExpectancy},
		GdpPerCapita:   &pb.SourcedNumber{Value: at.GDP, SourceId: source.GDPPerCapita},
		UrbanShare:     &pb.SourcedNumber{Value: at.UrbanShare, SourceId: source.UrbanShare},
		Gini:           &pb.SourcedNumber{Value: at.Gini, SourceId: source.Gini},
		FaithSourceId:  source.Faith,
		Currency:       &pb.SourcedName{Name: at.Currency.Unit, SourceId: at.Currency.Src},
		Polity:         &pb.SourcedName{Name: territory.PolityAt(year).NameVI, SourceId: content.PolitySourceID},
	}
	for i, share := range at.Faith {
		if share > 0 {
			facts.FaithShares = append(facts.FaithShares, &pb.FaithShare{Faith: content.FaithIDs[i], Share: share})
		}
	}
	return &pb.Residence{Territory: r.Territory, TerritoryName: territory.NameAt(year), Kind: r.Kind, Facts: facts}
}

func addHistoryNotes(residence *pb.Residence, notes []content.HistoryNote) {
	for _, note := range notes {
		residence.HistoryNotes = append(residence.HistoryNotes, &pb.HistoryNote{Id: note.ID, Text: note.Text, Source: note.Source})
	}
}

func amountPB(real, factor float64) *pb.MoneyAmount {
	return &pb.MoneyAmount{Real: real, Nominal: real * factor}
}

func businessPB(b engine.BusinessHolding, factor float64) *pb.BusinessHolding {
	out := &pb.BusinessHolding{Id: b.ID, Title: b.Title, Dark: b.Dark, Scale: b.Scale, Value: b.Value, LastProfit: b.LastProfit,
		Staff: int32(b.Staff), Years: int32(b.Years), Pledged: b.Pledged, Stage: b.Stage, Tone: b.Tone, Trouble: b.Trouble,
		OwnerShare: b.OwnerShare, Valuation: b.Valuation, Fund: b.Fund, Venture: b.Venture, Managed: b.Managed,
		ClosureRisk: b.ClosureRisk, Profits: b.Profits}
	for _, a := range b.Actions {
		out.Actions = append(out.Actions, &pb.BusinessAction{Verb: a.Verb, ChoiceId: a.ChoiceID, Title: a.Title,
			Amount: amountPB(a.Amount, factor), Gain: a.Gain, Enabled: a.Enabled, Reason: a.Reason})
	}
	return out
}

func investmentsPB(v engine.InvestmentView, factor float64) *pb.InvestmentView {
	out := &pb.InvestmentView{Pending: decisionPB(v.Pending, nil, factor)}
	for _, a := range v.Assets {
		out.Assets = append(out.Assets, &pb.AssetHolding{Id: a.ID, Title: a.Title, Transport: a.Transport, Value: a.Value})
	}
	for _, b := range v.Businesses {
		out.Businesses = append(out.Businesses, businessPB(b, factor))
	}
	for _, h := range v.Hobbies {
		out.Hobbies = append(out.Hobbies, &pb.HobbyHolding{Id: h.ID, Title: h.Title, Level: int32(h.Level)})
	}
	for _, h := range v.Habits {
		out.Habits = append(out.Habits, &pb.HabitHolding{Id: h.ID, Title: h.Title, Addicted: h.Addicted})
	}
	for _, s := range v.Options {
		out.Options = append(out.Options, &pb.SpendOption{
			Id: s.ID, ChoiceId: s.ChoiceID, Kind: s.Kind, Title: s.Title, Risk: s.Risk, Dark: s.Dark,
			Affordable: s.Affordable, Price: amountPB(s.Price, factor),
			Effects: effectsPB(s.Effects), Group: s.Group, GroupTitle: s.GroupTitle, GroupText: s.GroupText,
			Variant: s.Variant, Hint: s.Hint, Plan: s.Plan, JobSearch: s.JobSearch, Taken: s.Taken, Confirm: s.Confirm, Locked: s.Locked,
		})
		if s.Shortfall > 0 {
			out.Options[len(out.Options)-1].Shortfall = amountPB(s.Shortfall, factor)
		}
	}
	out.HomeItems = v.HomeItems
	out.MaxStakes = int32(v.MaxStakes)
	for _, g := range v.Lifestyle {
		group := &pb.LifestyleGroup{Id: g.ID, Title: g.Title, Text: g.Text}
		for _, o := range g.Options {
			group.Options = append(group.Options, &pb.LifestyleOption{Id: o.ID, ChoiceId: o.ChoiceID, Title: o.Title, Text: o.Text,
				Selected: o.Selected, Effects: effectsPB(o.Effects), Every: int32(o.Every), Cost: o.Cost, Return: o.Return, Spread: o.Spread})
		}
		out.Lifestyle = append(out.Lifestyle, group)
	}
	for _, a := range v.Autos {
		out.Autos = append(out.Autos, &pb.AutoSpend{Id: a.ID, ChoiceId: a.ChoiceID, Title: a.Title, Variant: a.Variant,
			Price: amountPB(a.Price, factor), Every: int32(a.Every), On: a.On})
	}
	return out
}

func spendingPB(options []engine.AfterlifeSpendOption) []*pb.AfterlifeSpendOption {
	out := make([]*pb.AfterlifeSpendOption, 0, len(options))
	for _, o := range options {
		out = append(out, &pb.AfterlifeSpendOption{
			Id: o.ID, ChoiceId: o.ChoiceID, Title: o.Title, Kind: o.Kind, Price: o.Price, Affordable: o.Affordable,
			Shortfall: o.Shortfall, Risk: o.Risk,
		})
	}
	return out
}

func focusOptionsPB(options []engine.FocusOption) []*pb.FocusOption {
	var out []*pb.FocusOption
	for _, o := range options {
		p := &pb.FocusOption{Id: o.ID, Name: o.Name, Default: o.Default}
		for _, e := range o.Effects {
			p.Effects = append(p.Effects, &pb.ChoiceEffect{Key: e.Key, Direction: int32(e.Direction)})
		}
		out = append(out, p)
	}
	return out
}

func workPB(w engine.WorkView) *pb.WorkView {
	focus := cmp.Or(w.ActiveFocus, w.Focus)
	if focus == "" {
		focus = "balanced"
	}
	var office *pb.OfficeView
	if o := w.Office; o != nil {
		office = &pb.OfficeView{Id: o.ID, Title: o.Title, Track: o.Track, Rank: int32(o.Rank), Top: o.Top}
	}
	return &pb.WorkView{
		Office:     office,
		Occupation: w.Occupation, OccupationName: w.OccupationName, Rank: w.Rank,
		RankName: w.RankName, Offers: jobOffersPB(w.Offers), Retired: w.Retired,
		Credentials: credentialsPB(w.Credentials), Focus: focus, Outfit: w.Outfit,
		FocusOptions: focusOptionsPB(w.FocusOptions), FocusStatus: w.FocusStatus, Searched: w.Searched,
		InsuredYears: int32(w.InsuredYears), Uninsured: w.Uninsured,
	}
}

func jobOffersPB(offers []engine.JobOffer) []*pb.JobOffer {
	var out []*pb.JobOffer
	for _, o := range offers {
		out = append(out, &pb.JobOffer{Id: o.ID, Name: o.Name, Pursuit: o.Pursuit, Sector: o.Sector})
	}
	return out
}

func credentialsPB(credentials []engine.CredentialView) []*pb.CredentialView {
	var out []*pb.CredentialView
	for _, c := range credentials {
		out = append(out, &pb.CredentialView{Id: c.ID, Name: c.Name, Recognised: c.Recognised, Forged: c.Forged})
	}
	return out
}

func moneyPB(m engine.Money) *pb.Money {
	if m.Year == 0 {
		return nil
	}
	amount := func(real float64) *pb.MoneyAmount {
		return &pb.MoneyAmount{Real: real, Nominal: real * m.NominalFactor}
	}
	return &pb.Money{
		Year: int32(m.Year), CurrencyId: m.CurrencyID, CurrencyUnit: m.CurrencyUnit, CurrencySymbol: m.CurrencySymbol,
		NetWorth: amount(m.NetWorth), YearlyIncome: amount(m.YearlyIncome), IncomeRank: int32(m.IncomeRank),
		LastYearChange: amount(m.LastYearChange), Savings: amount(m.Savings), Debt: amount(m.Debt),
		HouseholdIncome: m.HouseholdIncome, BelowSubsistence: m.BelowSubsistence,
		LivesWithParents: m.LivesWithParents, HouseholdNetWorth: amount(m.HouseholdNetWorth),
		PartnerIncome: amount(m.PartnerIncome),
		Budget: &pb.Budget{Food: amount(m.Budget.Food), Housing: amount(m.Budget.Housing),
			Transport: amount(m.Budget.Transport), Health: amount(m.Budget.Health), Other: amount(m.Budget.Other),
			Savings: amount(m.Budget.Savings), DebtPayment: amount(m.Budget.DebtPayment)},
	}
}

func picturePB(p *engine.Picture, afterlife *content.Afterlife) *pb.Picture {
	if p == nil {
		return nil
	}
	out := &pb.Picture{
		Kind: p.Kind, Setting: p.Setting, Era: p.Era, Time: p.Time, Season: p.Season, Weather: p.Weather,
		Costume: p.Costume, Focal: p.Focal, Props: p.Props, Overlays: p.Overlays, Realm: p.Realm, Depth: int32(p.Depth), Ghostly: p.Ghostly,
		Outfit: p.Outfit, Trade: p.Trade,
	}
	for _, f := range p.Figures {
		out.Figures = append(out.Figures, &pb.ScenePerson{Role: f.Role, Age: int32(f.Age), Sex: f.Sex, Outfit: f.Outfit})
	}
	if s := p.Soul; s != nil {
		out.Soul = &pb.PictureSoul{Role: s.Role, Rank: s.Rank, RankNo: int32(s.RankNo), Ranks: int32(s.Ranks)}
		if afterlife != nil && s.Role != "" {
			if role := afterlife.Role(s.Role); role != nil {
				out.Soul.RoleName = role.Name
				if rank := role.Rank(s.Rank); rank != nil {
					out.Soul.RankName = rank.Name
				}
			}
		}
	}
	return out
}

func effectsPB(effects []engine.ChoiceEffect) []*pb.ChoiceEffect {
	var out []*pb.ChoiceEffect
	for _, e := range effects {
		out = append(out, &pb.ChoiceEffect{Key: e.Key, Direction: int32(e.Direction), Delta: int32(e.Delta)})
	}
	return out
}

func decisionPB(d *engine.Decision, afterlife *content.Afterlife, factor float64) *pb.Decision {
	if d == nil {
		return nil
	}
	pd := &pb.Decision{EventId: d.EventID, Title: d.Title, Text: d.Text, Scene: d.Scene, Previous: d.Previous, Heavy: d.Heavy, Picture: picturePB(d.Picture, afterlife)}
	if m := d.Mortal; m != nil {
		pd.Mortal = &pb.MortalView{Year: int32(m.Year), Territory: m.Territory, TerritoryName: m.TerritoryName, PolityName: m.PolityName}
		if m.Figure != nil {
			pd.Mortal.Figure = figuresPB([]engine.Figure{*m.Figure})[0]
		}
	}
	for _, c := range d.Shown() {
		option := &pb.ChoiceOption{Id: c.ID, Label: c.Label, Risk: c.Risk, Effects: effectsPB(c.Effects), Detail: c.Detail, EndsSoul: c.EndsSoul}
		if c.Price > 0 {
			option.Price = amountPB(c.Price, factor)
		}
		if o := c.Offer; o != nil {
			option.Offer = &pb.JobOffer{Id: o.ID, Name: o.Name, Pursuit: o.Pursuit, Sector: o.Sector, RankName: o.RankName,
				Pay: amountPB(o.Pay, factor), Compared: o.Compared, PayChange: int32(o.PayChange), Reason: o.Reason}
		}
		if c.Prospect != nil {
			option.Prospect = figuresPB([]engine.Figure{*c.Prospect})[0]
		}
		pd.Choices = append(pd.Choices, option)
	}
	for _, fig := range d.Figures {
		pd.Figures = append(pd.Figures, &pb.ComparedAmount{Label: fig.Label, Amount: amountPB(fig.Amount, factor)})
	}
	return pd
}
