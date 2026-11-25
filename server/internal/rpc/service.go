// Package rpc is the ConnectRPC layer: guest auth, loading a Life by replay, calling the engine,
// persisting to Postgres. The engine knows nothing about this layer (ADR 0001).
package rpc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/gen/cestlavie/v1/cestlaviev1connect"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/store"
)

type ctxKey struct{}

// Service implements LifeService.
type Service struct {
	q *store.Queries
	c *content.Bundle
}

// NewHandler returns the path and http.Handler of LifeService (with guest auth attached).
func NewHandler(q *store.Queries, c *content.Bundle) (string, http.Handler) {
	s := &Service{q: q, c: c}
	return cestlaviev1connect.NewLifeServiceHandler(s, connect.WithInterceptors(s.auth()))
}

func hashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

func (s *Service) auth() connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if req.Spec().Procedure == cestlaviev1connect.LifeServiceCreateGuestSoulProcedure {
				return next(ctx, req)
			}
			tok, ok := strings.CutPrefix(req.Header().Get("Authorization"), "Bearer ")
			if !ok || tok == "" {
				return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("missing token"))
			}
			soul, err := s.q.GetSoulByTokenHash(ctx, hashToken(tok))
			if err != nil {
				return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("invalid token"))
			}
			return next(context.WithValue(ctx, ctxKey{}, soul.ID), req)
		}
	})
}

func soulID(ctx context.Context) uuid.UUID { return ctx.Value(ctxKey{}).(uuid.UUID) }

func (s *Service) CreateGuestSoul(ctx context.Context, msg *connect.Request[pb.CreateGuestSoulRequest]) (*connect.Response[pb.CreateGuestSoulResponse], error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	tok := hex.EncodeToString(raw[:])
	soul, err := s.q.CreateSoul(ctx, hashToken(tok))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&pb.CreateGuestSoulResponse{SoulId: soul.ID.String(), Token: tok}), nil
}

func (s *Service) StartLife(ctx context.Context, msg *connect.Request[pb.StartLifeRequest]) (*connect.Response[pb.StartLifeResponse], error) {
	req := msg.Msg
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	seed := int64(binary.BigEndian.Uint64(raw[:]) >> 1) // 63 bits, non-negative
	l, err := engine.Start(s.c, uint64(seed), engine.Birth{Year: int(req.BirthYear), Territory: req.Territory})
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	o := l.Origin()
	row, err := s.q.CreateLife(ctx, store.CreateLifeParams{
		SoulID: soulID(ctx), Seed: seed, BirthYear: int32(o.Year), Territory: o.Territory, ContentVersion: s.c.Version,
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&pb.StartLifeResponse{Life: view(row, l)}), nil
}

func (s *Service) GetLife(ctx context.Context, msg *connect.Request[pb.GetLifeRequest]) (*connect.Response[pb.GetLifeResponse], error) {
	req := msg.Msg
	row, l, err := s.load(ctx, req.LifeId)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.GetLifeResponse{Life: view(row, l)}), nil
}

func (s *Service) Advance(ctx context.Context, msg *connect.Request[pb.AdvanceRequest]) (*connect.Response[pb.AdvanceResponse], error) {
	req := msg.Msg
	row, l, err := s.load(ctx, req.LifeId)
	if err != nil {
		return nil, err
	}
	years := l.Advance()
	if l.Status() == engine.Dead && row.Status != string(engine.Dead) {
		row.Status = string(engine.Dead)
	}
	if err := s.q.SaveProgress(ctx, store.SaveProgressParams{ID: row.ID, Status: row.Status, Snapshot: snapshot(l)}); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := &pb.AdvanceResponse{Life: view(row, l)}
	for _, y := range years {
		out.Years = append(out.Years, yearPB(y))
	}
	return connect.NewResponse(out), nil
}

func (s *Service) Choose(ctx context.Context, msg *connect.Request[pb.ChooseRequest]) (*connect.Response[pb.ChooseResponse], error) {
	req := msg.Msg
	row, l, err := s.load(ctx, req.LifeId)
	if err != nil {
		return nil, err
	}
	if int(req.DecisionNo) != len(row.Choices) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("stale decision_no"))
	}
	if row.Status == string(engine.Dead) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("the Life has ended"))
	}
	l.Advance() // reach the pending decision card (deterministic)
	entries, err := l.Choose(req.ChoiceId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	n, err := s.q.AppendChoice(ctx, store.AppendChoiceParams{
		ID: row.ID, Column2: req.ChoiceId, Column3: int32(len(row.Choices)), Snapshot: snapshot(l),
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if n == 0 {
		return nil, connect.NewError(connect.CodeAborted, errors.New("duplicate choice or the Life changed"))
	}
	row.Choices = append(row.Choices, req.ChoiceId)
	out := &pb.ChooseResponse{Life: view(row, l)}
	for _, e := range entries {
		out.Outcome = append(out.Outcome, entryPB(e))
	}
	return connect.NewResponse(out), nil
}

// SetPursuit changes the Pursuit while the client clock runs: the action is logged with the
// choices, and the stretch after at_year is re-simulated for the client to play instead.
func (s *Service) SetPursuit(ctx context.Context, msg *connect.Request[pb.SetPursuitRequest]) (*connect.Response[pb.SetPursuitResponse], error) {
	req := msg.Msg
	row, l, err := s.load(ctx, req.LifeId)
	if err != nil {
		return nil, err
	}
	if int(req.DecisionNo) != len(row.Choices) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("stale decision_no"))
	}
	if row.Status == string(engine.Dead) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("the Life has ended"))
	}
	if err := l.SetPursuit(int(req.AtYear), req.Main, req.Secondary); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	action := engine.PursuitAction(int(req.AtYear), req.Main, req.Secondary)
	n, err := s.q.AppendChoice(ctx, store.AppendChoiceParams{
		ID: row.ID, Column2: action, Column3: int32(len(row.Choices)), Snapshot: snapshot(l),
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if n == 0 {
		return nil, connect.NewError(connect.CodeAborted, errors.New("duplicate action or the Life changed"))
	}
	row.Choices = append(row.Choices, action)
	years := l.Advance()
	if l.Status() == engine.Dead {
		row.Status = string(engine.Dead)
		if err := s.q.SaveProgress(ctx, store.SaveProgressParams{ID: row.ID, Status: row.Status, Snapshot: snapshot(l)}); err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
	}
	out := &pb.SetPursuitResponse{Life: view(row, l)}
	for _, y := range years {
		out.Years = append(out.Years, yearPB(y))
	}
	return connect.NewResponse(out), nil
}

// load reads the Life row (of the right Soul) and rebuilds the engine by replay.
func (s *Service) load(ctx context.Context, id string) (store.Life, *engine.Life, error) {
	lid, err := uuid.Parse(id)
	if err != nil {
		return store.Life{}, nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid life_id"))
	}
	row, err := s.q.GetLife(ctx, store.GetLifeParams{ID: lid, SoulID: soulID(ctx)})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Life{}, nil, connect.NewError(connect.CodeNotFound, errors.New("no such Life"))
	} else if err != nil {
		return store.Life{}, nil, connect.NewError(connect.CodeInternal, err)
	}
	if row.ContentVersion != s.c.Version {
		return store.Life{}, nil, connect.NewError(connect.CodeFailedPrecondition,
			errors.New("the Life was created with a different content version and cannot be reproduced"))
	}
	l, err := engine.Replay(s.c, uint64(row.Seed), engine.Birth{Year: int(row.BirthYear), Territory: row.Territory}, row.Choices)
	if err != nil {
		return store.Life{}, nil, connect.NewError(connect.CodeInternal, err)
	}
	return row, l, nil
}

func snapshot(l *engine.Life) []byte {
	b, _ := json.Marshal(map[string]any{
		"year": l.Year(), "age": l.Age(), "status": l.Status(), "stats": l.Stats(), "skills": l.Skills(),
	})
	return b
}

func view(row store.Life, l *engine.Life) *pb.LifeView {
	st := pb.LifeStatus_LIFE_STATUS_RUNNING
	if row.Status == string(engine.Dead) || l.Status() == engine.Dead {
		st = pb.LifeStatus_LIFE_STATUS_DEAD
	}
	o := l.Origin()
	t := l.Territory()
	main, second := l.Pursuit()
	v := &pb.LifeView{
		LifeId: row.ID.String(), BirthYear: row.BirthYear,
		Territory: o.Territory, TerritoryName: t.NameVI, PolityName: t.PolityAt(o.Year).NameVI,
		Standing: o.Standing, Faith: o.Faith, IncomeFifth: int32(o.IncomeFifth),
		Year: int32(l.Year()), Age: int32(l.Age()), Stats: statsPB(l.Stats()),
		Status: st, DecisionNo: int32(len(row.Choices)), ContentVersion: row.ContentVersion,
		Skills: skillsPB(l.Skills()), PursuitMain: main, PursuitSecondary: second, Figures: figuresPB(l.Figures()),
	}
	for _, p := range l.Pursuits() {
		v.Pursuits = append(v.Pursuits, &pb.PursuitInfo{
			Id: p.ID, Name: p.Name, MinAge: int32(p.MinAge), MaxAge: int32(p.MaxAge), Available: p.Available,
		})
	}
	for _, d := range l.Deeds() {
		v.Deeds = append(v.Deeds, &pb.Deed{Year: int32(d.Year), Age: int32(d.Age), Kind: d.Kind, EventId: d.EventID})
	}
	if lg := l.Legacy(); lg != nil {
		v.Legacy = &pb.Legacy{
			Wealth: int32(lg.Wealth), Power: int32(lg.Power), Longevity: int32(lg.Longevity),
			Happiness: int32(lg.Happiness), Lineage: int32(lg.Lineage), HistoricalMark: int32(lg.HistoricalMark),
		}
	}
	return v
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
		out = append(out, &pb.Figure{
			Id: int32(f.ID), Name: f.Name, Role: f.Role, Age: int32(f.Age), Alive: f.Alive,
			Attachment: int32(f.Attachment), Loyalty: int32(f.Loyalty),
		})
	}
	return out
}

func statsPB(s engine.Stats) *pb.Stats {
	return &pb.Stats{
		Health: int32(s.Health), Happiness: int32(s.Happiness), Relations: int32(s.Relations), Knowledge: int32(s.Knowledge),
		Wealth: int32(s.Wealth), Power: int32(s.Power), Renown: int32(s.Renown), Heat: int32(s.Heat), Underworld: int32(s.Underworld),
	}
}

func entryPB(e engine.Entry) *pb.Entry {
	out := &pb.Entry{EventId: e.EventID, Title: e.Title, Text: e.Text, Explanation: e.Explanation}
	for _, ef := range e.Effects {
		out.Effects = append(out.Effects, &pb.Effect{Stat: ef.Stat, Delta: int32(ef.Delta)})
	}
	return out
}

func yearPB(y engine.Year) *pb.Year {
	out := &pb.Year{
		Year: int32(y.Year), Age: int32(y.Age), Died: y.Died, Stats: statsPB(y.Stats),
		Skills: skillsPB(y.Skills), Figures: figuresPB(y.Figures), OpenPursuits: y.Open,
	}
	for _, e := range y.Entries {
		out.Entries = append(out.Entries, entryPB(e))
	}
	if d := y.Decision; d != nil {
		pd := &pb.Decision{EventId: d.EventID, Title: d.Title, Text: d.Text}
		for _, c := range d.Choices {
			pd.Choices = append(pd.Choices, &pb.ChoiceOption{Id: c.ID, Label: c.Label, Risk: c.Risk})
		}
		out.Decision = pd
	}
	return out
}
