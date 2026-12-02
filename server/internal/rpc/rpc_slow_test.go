//go:build slow

package rpc_test

import (
	"context"
	"fmt"
	"io/fs"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"google.golang.org/protobuf/proto"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/gen/cestlavie/v1/cestlaviev1connect"
	"cestlavie/server/internal/rpc"
	"cestlavie/server/internal/store"
)

// contentWithout is the shipped content directory without the named files.
func contentWithout(t testing.TB, skip ...string) fs.FS {
	t.Helper()
	root, files := os.DirFS("../../../content"), fstest.MapFS{}
	err := fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || slices.Contains(skip, p) {
			return err
		}
		raw, err := fs.ReadFile(root, p)
		files[p] = &fstest.MapFile{Data: raw}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// One Postgres container for the whole package (ADR 0004).
var dsn string

func TestMain(m *testing.M) {
	ctx := context.Background()
	// Every Soul the cache hands out is checked against a fresh replay (ADR 0025).
	_ = os.Setenv("CLV_SOULCACHE_VERIFY", "1")
	pg, err := tcpostgres.Run(ctx, "postgres:17-alpine",
		tcpostgres.WithDatabase("cestlavie"), tcpostgres.WithUsername("test"), tcpostgres.WithPassword("test"),
		tcpostgres.BasicWaitStrategies(), testcontainers.WithWaitStrategy(wait.ForListeningPort("5432/tcp")),
	)
	if err != nil {
		println("cannot start Postgres (Docker required):", err.Error())
		os.Exit(1)
	}
	dsn, err = pg.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		println(err.Error())
		os.Exit(1)
	}
	code := m.Run()
	_ = pg.Terminate(ctx)
	os.Exit(code)
}

// startServer builds a fresh "server process" (pool + handler) on the same database.
func startServer(t testing.TB) (client cestlaviev1connect.LifeServiceClient, setToken func(string), stop func()) {
	t.Helper()
	b, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	return startServerWithContent(t, b)
}

func startServerWithContent(t testing.TB, b *content.Bundle) (client cestlaviev1connect.LifeServiceClient, setToken func(string), stop func()) {
	t.Helper()
	ctx := context.Background()
	if err := store.Migrate(ctx, dsn); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	accounts, err := rpc.NewAccounts(pool, "https://game.example", nil)
	if err != nil {
		t.Fatal(err)
	}
	mux.Handle(rpc.NewHandler(store.New(pool), b, accounts))
	srv := httptest.NewServer(mux)

	token := ""
	auth := connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if token != "" {
				req.Header().Set("Authorization", "Bearer "+token)
			}
			return next(ctx, req)
		}
	})
	client = cestlaviev1connect.NewLifeServiceClient(srv.Client(), srv.URL, connect.WithInterceptors(auth))
	return client, func(s string) { token = s }, func() { srv.Close(); pool.Close() }
}

// Advance sends each history note once per Life, across batches and a retried batch.
func TestAdvanceHistoryNotes(t *testing.T) {
	ctx := context.Background()
	client, setToken, stop := startServer(t)
	defer stop()
	guest, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	setToken(guest.Msg.Token)

	const noteID = "history-uk-1900-1945-01"
	for attempt := 0; attempt < 5; attempt++ {
		start, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1901, Territory: "uk"}))
		if err != nil {
			t.Fatal(err)
		}
		life := start.Msg.Life
		count := 0
		years := 0
		batches := 0
		cursor := life.DecisionNo
		req := &pb.AdvanceRequest{LifeId: life.LifeId, DecisionNo: &cursor}
		for batchNo := 0; batchNo < 3; batchNo++ {
			batch, err := client.Advance(ctx, connect.NewRequest(req))
			if err != nil {
				t.Fatal(err)
			}
			life = batch.Msg.Life
			if batchNo == 0 {
				retry, err := client.Advance(ctx, connect.NewRequest(req))
				if err != nil || !proto.Equal(withoutNotices(batch.Msg), withoutNotices(retry.Msg)) {
					t.Fatalf("retry did not reproduce the first batch: %v", err)
				}
			}
			if len(life.Residence.GetHistoryNotes()) != 0 {
				t.Fatal("Advance snapshot repeated notes outside the year feed")
			}
			for _, year := range batch.Msg.Years {
				for _, note := range year.Residence.GetHistoryNotes() {
					if note.Id == noteID {
						count++
					}
				}
			}
			years += len(batch.Msg.Years)
			batches++
			card := lastDecision(batch.Msg)
			if life.Stage != "life" || len(card.GetChoices()) == 0 {
				break
			}
			chosen, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
				LifeId: life.LifeId, DecisionNo: life.DecisionNo, ChoiceId: card.Choices[0].Id,
			}))
			if err != nil {
				t.Fatal(err)
			}
			cursor = chosen.Msg.Life.DecisionNo
		}
		if count != 1 {
			t.Fatalf("note %s appeared %d times in %d years", noteID, count, years)
		}
		if batches > 1 {
			return
		}
	}
	t.Fatal("could not exercise a multi-batch Life")
}

// Guest Soul → Life → advance to a decision card → choose; after a server restart
// the Life is rebuilt identically and can be played on to death.
func TestLifeSurvivesServerRestart(t *testing.T) {
	ctx := context.Background()
	client, setToken, stop := startServer(t)

	if _, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("must require a token, got: %v", err)
	}
	soul, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	setToken(soul.Msg.Token)

	startReq := &pb.StartLifeRequest{BirthYear: 1900, Territory: "uk", Name: "  An Bình  "}
	start, err := client.StartLife(ctx, connect.NewRequest(startReq))
	if err != nil {
		t.Fatal(err)
	}
	lifeID := start.Msg.Life.LifeId
	// The player's year/Territory override is honoured and bad ones are refused.
	if l := start.Msg.Life; l.BirthYear != 1900 || l.Territory != "uk" || l.PolityName == "" || l.IncomeFifth < 1 || l.IncomeFifth > 5 {
		t.Fatalf("override not honoured: %+v", l)
	}
	if got := start.Msg.Life.GetIdentity().GetName(); got != "An Bình" {
		t.Fatalf("first Life name = %q", got)
	}
	// The 1900 and 1901 UK rows give the first two cohort hazards. Age two
	// survival (87.017%) differs from applying the birth-year row at both ages.
	curve := start.Msg.Life.GetCohortSurvival()
	if start.Msg.Life.GetBirthLifeExpectancy() != 47 || len(curve) < 3 ||
		curve[0] != 1 || math.Abs(curve[2]-0.8701726) > 1e-7 || curve[len(curve)-1] != 0 {
		t.Fatalf("invalid UK 1900 birth expectancy or cohort curve: %v", curve)
	}
	facts := start.Msg.Life.GetResidence().GetFacts()
	if facts.GetYear() != 1900 || facts.GetPopulation().GetValue() != 37980000 ||
		facts.GetPopulation().GetSourceId() != "gapminder" || facts.GetLifeExpectancy().GetValue() != 47 ||
		facts.GetGdpPerCapita().GetValue() != 7005 || facts.GetUrbanShare().GetValue() != 0.72 ||
		facts.GetGini().GetValue() != 0.52 || facts.GetFaithSourceId() != "estimate" ||
		facts.GetCurrency().GetSourceId() != "uk_currency" ||
		facts.GetPolity().GetSourceId() != "polity_timeline" ||
		facts.GetPolity().GetName() != "Vương quốc Liên hiệp Anh và Ireland" {
		t.Fatalf("invalid UK 1900 facts: %v", facts)
	}
	// ADR 0011: a newborn owns no money; the family's wealth is the household balance.
	if money := start.Msg.Life.GetMoney(); money.GetYear() != 1900 || !money.GetHouseholdIncome() || !money.GetLivesWithParents() ||
		money.GetNetWorth().GetReal() != 0 || money.GetHouseholdNetWorth().GetReal() <= 0 ||
		money.GetYearlyIncome().GetNominal() <= 0 || money.GetIncomeRank() <= 0 {
		t.Fatalf("StartLife has an incomplete Money snapshot: %v", money)
	}
	for _, bad := range []*pb.StartLifeRequest{{Territory: "atlantis"}, {BirthYear: 1700}} {
		if _, err := client.StartLife(ctx, connect.NewRequest(bad)); connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Fatalf("StartLife(%v) must be rejected, got: %v", bad, err)
		}
	}
	drawn, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{}))
	if err != nil || drawn.Msg.Life.Territory == "" || drawn.Msg.Life.BirthYear < 1850 || drawn.Msg.Life.BirthYear > 2075 {
		t.Fatalf("a default start must draw year and Territory: %v %v", drawn, err)
	}
	// Every Soul left behind counts against MaxRunningSouls, which workCheckpoint needs room under.
	dropSoul(t, ctx, client, drawn.Msg.Life.LifeId)

	adv, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: lifeID}))
	if err != nil {
		t.Fatal(err)
	}
	// Random seed: the Life may die before a decision card; retry with a new Life if so.
	// The card used below must come at age 7 or later (the Pursuit change needs a Pursuit open at that age), so
	// earlier cards (the primary-school passage card comes at 6, ADR 0020) are answered with their first choice.
	for tries := 0; (lastDecision(adv.Msg) == nil || adv.Msg.Years[len(adv.Msg.Years)-1].Age < 7) && tries < 200; tries++ {
		if d := lastDecision(adv.Msg); d != nil {
			if _, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
				LifeId: lifeID, DecisionNo: adv.Msg.Life.DecisionNo, ChoiceId: d.Choices[0].Id,
			})); err != nil {
				t.Fatal(err)
			}
		} else {
			dropSoul(t, ctx, client, lifeID)
			if start, err = client.StartLife(ctx, connect.NewRequest(startReq)); err != nil {
				t.Fatal(err)
			}
			lifeID = start.Msg.Life.LifeId
		}
		if adv, err = client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: lifeID})); err != nil {
			t.Fatal(err)
		}
	}
	dec := lastDecision(adv.Msg)
	if dec == nil || adv.Msg.Years[len(adv.Msg.Years)-1].Age < 7 {
		t.Fatal("never reached a decision card at age 7 or later")
	}
	year := adv.Msg.Years[len(adv.Msg.Years)-1]
	if got := adv.Msg.Life.GetLifeHappiness(); len(got) != int(year.Age)+1 ||
		got[year.Age] != year.GetStats().GetHappiness() {
		t.Fatalf("yearly Happiness does not match the years played: %v", got)
	}
	money := year.GetMoney()
	budget := money.GetBudget()
	income := money.GetYearlyIncome()
	if income.GetReal() <= 0 || income.GetNominal() <= 0 || money.GetCurrencyId() == "" ||
		budget.GetFood().GetNominal() <= 0 || !proto.Equal(money, adv.Msg.Life.GetMoney()) {
		t.Fatalf("Advance did not return a complete year budget and matching Money snapshot: %v", money)
	}
	rank := int32(50)
	if year.Age < 18 {
		rank = 20*adv.Msg.Life.GetIncomeFifth() - 10
	}
	if money.GetIncomeRank() != rank || money.GetHouseholdIncome() != (year.Age < 18) {
		t.Fatalf("age %d income snapshot has the wrong rank or source: %v", year.Age, money)
	}
	factor := income.GetNominal() / income.GetReal()
	lines := []*pb.MoneyAmount{budget.GetFood(), budget.GetHousing(), budget.GetTransport(),
		budget.GetHealth(), budget.GetOther(), budget.GetSavings(), budget.GetDebtPayment()}
	var total float64
	for _, line := range lines {
		total += line.GetReal()
	}
	if math.Abs(total-income.GetReal()) > 1e-8 {
		t.Fatalf("budget lines sum to %v real dollars, want the yearly income %v", total, income.GetReal())
	}
	for _, amount := range append(lines, money.GetNetWorth(), money.GetLastYearChange(), money.GetSavings(), money.GetDebt()) {
		want := amount.GetReal() * factor
		if amount == nil || math.Abs(amount.GetNominal()-want) > max(1e-8, math.Abs(want)*1e-12) {
			t.Fatalf("Money amount is missing or has the wrong nominal value: %v", amount)
		}
	}
	choice, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
		LifeId: lifeID, DecisionNo: adv.Msg.Life.DecisionNo, ChoiceId: dec.Choices[0].Id,
	}))
	if err != nil {
		t.Fatal(err)
	}
	if choice.Msg.Life.DecisionNo != adv.Msg.Life.DecisionNo+1 || len(choice.Msg.Outcome) == 0 {
		t.Fatalf("choice was not recorded: %+v", choice.Msg)
	}
	checkpoint, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: lifeID}))
	if err != nil {
		t.Fatal(err)
	}
	if chosenMoney := choice.Msg.Life.GetMoney(); chosenMoney == nil || !proto.Equal(chosenMoney, checkpoint.Msg.Life.GetMoney()) {
		t.Fatalf("GetLife did not replay the Money snapshot after Choose: got %v, want %v", checkpoint.Msg.Life.GetMoney(), chosenMoney)
	}
	// Choosing again with the old decision_no must be rejected (duplicate-write guard).
	if _, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
		LifeId: lifeID, DecisionNo: adv.Msg.Life.DecisionNo, ChoiceId: dec.Choices[0].Id,
	})); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("stale decision_no must be rejected, got: %v", err)
	}
	// A Pursuit change while the client clock runs: an unavailable one is refused, a valid one is
	// logged next to the choices and survives the restart below.
	cardYear := adv.Msg.Years[len(adv.Msg.Years)-1].Year
	if _, err := client.SetPursuit(ctx, connect.NewRequest(&pb.SetPursuitRequest{
		LifeId: lifeID, DecisionNo: choice.Msg.Life.DecisionNo, AtYear: cardYear, Main: "no_such_pursuit",
	})); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("an unavailable Pursuit must be rejected, got: %v", err)
	}
	sp, err := client.SetPursuit(ctx, connect.NewRequest(&pb.SetPursuitRequest{
		LifeId: lifeID, DecisionNo: choice.Msg.Life.DecisionNo, AtYear: cardYear, Main: "study", Secondary: "daily",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if v := sp.Msg.Life; v.DecisionNo <= choice.Msg.Life.DecisionNo || v.PursuitMain != "study" || v.PursuitSecondary != "daily" || len(v.Figures) == 0 {
		t.Fatalf("Pursuit change was not recorded: %+v", v)
	}
	before, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: lifeID}))
	if err != nil {
		t.Fatal(err)
	}
	employed := workCheckpoint(t, ctx, client)

	// --- Restart the server: new pool and handler, data survives only in Postgres ---
	stop()
	client, setToken, stop = startServer(t)
	defer stop()
	setToken(soul.Msg.Token)

	after, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: lifeID}))
	if err != nil {
		t.Fatalf("Life could not be rebuilt after restart: %v", err)
	}
	if !sameView(before.Msg.Life, after.Msg.Life) {
		t.Fatalf("rebuilt Life differs from before the restart:\n%v\n%v", before.Msg.Life, after.Msg.Life)
	}
	if got := after.Msg.Life.GetIdentity().GetName(); got != "An Bình" {
		t.Fatalf("first Life name after restart = %q", got)
	}
	workAfter, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: employed.LifeId}))
	if err != nil || !proto.Equal(employed.Work, workAfter.Msg.Life.Work) ||
		!proto.Equal(employed.Investments, workAfter.Msg.Life.Investments) {
		t.Fatalf("Work, Focus and investments did not survive restart: %v, %v", workAfter, err)
	}
	// Play on until death.
	for i := 0; i < 100; i++ {
		a, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: lifeID}))
		if err != nil {
			t.Fatal(err)
		}
		if a.Msg.Life.Status == pb.LifeStatus_LIFE_STATUS_DEAD {
			return
		}
		d := lastDecision(a.Msg)
		if d == nil {
			t.Fatal("Advance stopped without death or a card")
		}
		if _, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
			LifeId: lifeID, DecisionNo: a.Msg.Life.DecisionNo, ChoiceId: d.Choices[0].Id,
		})); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("the Life never ended")
}

func workCheckpoint(t *testing.T, ctx context.Context, client cestlaviev1connect.LifeServiceClient) *pb.LifeView {
	t.Helper()
	for range 8 {
		start, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1950, Territory: "uk"}))
		if err != nil {
			t.Fatal(err)
		}
		id := start.Msg.Life.LifeId
		for range 20 {
			a, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: id}))
			if err != nil {
				t.Fatal(err)
			}
			for _, y := range a.Msg.Years {
				offers := y.GetWork().GetOffers()
				if len(offers) == 0 {
					continue
				}
				focused, err := client.ActOnWork(ctx, connect.NewRequest(&pb.ActOnWorkRequest{
					LifeId: id, DecisionNo: a.Msg.Life.DecisionNo, AtYear: y.Year, Action: "focus", Target: "health",
				}))
				if err != nil {
					t.Fatal(err)
				}
				if len(focused.Msg.Years) != 1 || y.GetDecision() == nil ||
					!proto.Equal(focused.Msg.Years[0].GetDecision(), y.GetDecision()) {
					t.Fatal("Focus change altered the pending job board")
				}
				investments := focused.Msg.Years[0].GetInvestments()
				bicycle := slices.IndexFunc(investments.GetOptions(), func(option *pb.SpendOption) bool {
					return option.GetId() == "bicycle" && option.GetAffordable()
				})
				if bicycle < 0 {
					t.Fatal("the working-age Year should quote an affordable bicycle")
				}
				bought, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
					LifeId: id, DecisionNo: focused.Msg.Life.DecisionNo, ChoiceId: investments.Options[bicycle].GetChoiceId(),
				}))
				if err != nil {
					t.Fatal(err)
				}
				if got := bought.Msg.Life.GetInvestments().GetAssets(); len(got) != 1 || got[0].GetId() != "bicycle" ||
					bought.Msg.Life.GetMoney().GetYear() != y.Year {
					t.Fatalf("the purchase must belong to the quoted year: %v", bought.Msg.Life)
				}
				_, err = client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
					LifeId: id, DecisionNo: bought.Msg.Life.DecisionNo, ChoiceId: y.GetDecision().GetChoices()[0].GetId(),
				}))
				if err != nil {
					t.Fatal(err)
				}
				checkpoint, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: id}))
				if err != nil {
					t.Fatal(err)
				}
				if w := checkpoint.Msg.Life.GetWork(); w.GetOccupation() != offers[0].Id || w.GetRank() == "" || w.GetFocus() != "health" {
					t.Fatalf("replayed work checkpoint = %v", w)
				}
				return checkpoint.Msg.Life
			}
			d := lastDecision(a.Msg)
			if d == nil || a.Msg.Life.Status != pb.LifeStatus_LIFE_STATUS_RUNNING {
				break
			}
			if _, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
				LifeId: id, DecisionNo: a.Msg.Life.DecisionNo, ChoiceId: d.Choices[0].Id,
			})); err != nil {
				t.Fatal(err)
			}
		}
		dropSoul(t, ctx, client, id)
	}
	t.Fatal("no Life reached its first job offers")
	return nil
}

// dropSoul deletes a Soul a test is done with, so a long search stays under the account's limit of running Souls.
func dropSoul(t *testing.T, ctx context.Context, client cestlaviev1connect.LifeServiceClient, id string) {
	t.Helper()
	if _, err := client.DeleteSoul(ctx, connect.NewRequest(&pb.DeleteSoulRequest{LifeId: id})); err != nil {
		t.Fatal(err)
	}
}

// An account holds at most MaxRunningSouls running Souls: the next start is refused until one is deleted, and a
// deleted Soul is gone from the list and can no longer be opened.
func TestSoulLimitAndDelete(t *testing.T) {
	ctx := context.Background()
	client, setToken, stop := startServer(t)
	defer stop()
	guest, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	setToken(guest.Msg.Token)
	var ids []string
	for range rpc.MaxRunningSouls {
		res, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1950, Territory: "uk"}))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, res.Msg.Life.LifeId)
	}
	if _, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{})); connect.CodeOf(err) != connect.CodeResourceExhausted {
		t.Fatalf("a start past the limit must be refused with resource_exhausted, got %v", err)
	}
	list, err := client.ListSouls(ctx, connect.NewRequest(&pb.ListSoulsRequest{}))
	if err != nil || list.Msg.MaxRunning != rpc.MaxRunningSouls || len(list.Msg.Souls) != rpc.MaxRunningSouls ||
		list.Msg.Souls[0].Name == "" {
		t.Fatalf("ListSouls = %v (max %d, want %d named Souls), %v", len(list.Msg.GetSouls()), list.Msg.GetMaxRunning(), rpc.MaxRunningSouls, err)
	}
	dropSoul(t, ctx, client, ids[0])
	if _, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: ids[0]})); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("a deleted Soul must be gone, got %v", err)
	}
	if _, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{})); err != nil {
		t.Fatalf("a start after a delete must succeed: %v", err)
	}
}

func lastDecision(a *pb.AdvanceResponse) *pb.Decision {
	if n := len(a.Years); n > 0 {
		return a.Years[n-1].Decision
	}
	return nil
}

func sameView(a, b *pb.LifeView) bool {
	return proto.Equal(a.GetMoney(), b.GetMoney()) &&
		a.LifeId == b.LifeId && a.Year == b.Year && a.Age == b.Age && a.DecisionNo == b.DecisionNo &&
		a.Status == b.Status && a.ContentVersion == b.ContentVersion &&
		a.Territory == b.Territory && a.Standing == b.Standing && a.Faith == b.Faith && a.IncomeFifth == b.IncomeFifth &&
		a.Stats.Health == b.Stats.Health && a.Stats.Happiness == b.Stats.Happiness &&
		a.Stats.Relations == b.Stats.Relations && a.Stats.Knowledge == b.Stats.Knowledge &&
		a.Stats.Wealth == b.Stats.Wealth && a.Stats.Heat == b.Stats.Heat &&
		a.PursuitMain == b.PursuitMain && a.PursuitSecondary == b.PursuitSecondary && len(a.Figures) == len(b.Figures)
}

// A Soul chains Life → Judgment → Afterlife → Rebirth Gate → Life through the same RPCs, and the whole
// chain is rebuilt identically after a server restart.
func TestReopenMigratedJudgment(t *testing.T) {
	ctx := context.Background()
	b, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	const birthYear = 1984
	const deathYear = birthYear + 1
	b.Investment.Spends = append(b.Investment.Spends, content.Spend{ID: "test_move_to_usa", MoveTo: "usa"})
	// The spend simulates the birth year in Vietnam before changing Residence.
	b.World.Territory("vietnam_north").At(birthYear).Mortality = content.NewMortality(0, 0, 1)
	b.World.Territory("usa").At(deathYear).Mortality = content.NewMortality(1, 0, 1)
	b.Afterlife.Judgments = []*content.Judgment{{
		Cosmology: "underworld", Faiths: content.FaithIDs,
		Rules: []content.JudgmentRule{{Realm: "ten_courts", Text: "Phiên xử đã xong."}},
	}}
	client, setToken, stop := startServerWithContent(t, b)
	defer stop()
	guest, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	setToken(guest.Msg.GetToken())
	start, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: birthYear, Territory: "vietnam_north"}))
	if err != nil {
		t.Fatal(err)
	}
	life := start.Msg.GetLife()
	id := life.GetLifeId()
	moved, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
		LifeId: id, DecisionNo: life.GetDecisionNo(), ChoiceId: fmt.Sprintf("invest:%d:spend:test_move_to_usa", birthYear),
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got := moved.Msg.GetLife().GetResidence().GetTerritory(); got != "usa" {
		t.Fatalf("Residence after moving = %q, want usa", got)
	}
	death, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: id}))
	if err != nil {
		t.Fatal(err)
	}
	last := death.Msg.GetYears()
	if len(last) != 1 || last[0].GetYear() != deathYear || !last[0].GetDied() || last[0].GetPicture().GetCostume() != "western_modern" {
		t.Fatalf("expected a final mortal Picture in %d with the US costume, got %v", deathYear, last)
	}
	reopened, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: id}))
	if err != nil {
		t.Fatal(err)
	}
	life = reopened.Msg.GetLife()
	if life.GetStage() != "judgment" || life.GetTerritory() != "vietnam_north" ||
		life.GetResidence().GetTerritory() != "usa" || life.GetYear() != deathYear {
		t.Fatalf("reopened Judgment must keep the birth Territory and the final Residence: %v", life)
	}

	if _, err = client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
		LifeId: id, DecisionNo: life.GetDecisionNo(), ChoiceId: "continue",
	})); err != nil {
		t.Fatal(err)
	}
	afterlife, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: id}))
	if err != nil {
		t.Fatal(err)
	}
	years := afterlife.Msg.GetYears()
	if len(years) == 0 {
		t.Fatal("the Afterlife should advance past Judgment")
	}
	soul := years[0].GetPicture().GetSoul()
	if soul.GetRoleName() != "Quan trường cõi âm" || soul.GetRankName() != "Cô hồn lang thang" {
		t.Fatalf("the first Afterlife Picture should carry its Role and rank names: %v", soul)
	}
}

func TestSoulChainsLifeAfterlifeLife(t *testing.T) {
	ctx := context.Background()
	// No Afterlife cards: the arrival milestone card is queued by id, so its file is left out, not only its card.
	b, err := content.Load(contentWithout(t, "events/afterlife_milestones.yml"))
	if err != nil {
		t.Fatal(err)
	}
	b.Afterlife.Judgments = []*content.Judgment{{
		Cosmology: "underworld", Faiths: content.FaithIDs,
		Rules: []content.JudgmentRule{{Realm: "ten_courts", Text: "Phiên xử đã xong."}},
	}}
	b.Afterlife.Roles = nil
	for _, im := range b.Afterlife.Imprints { // an Imprint's quest step would break the capped batch too
		im.Quests = nil
	}
	b.Events = slices.DeleteFunc(b.Events, func(e *content.Event) bool { return len(e.Realms) > 0 })
	underworld := b.Afterlife.Cosmology("underworld").Money
	underworld.FuneralEndowment, underworld.OfferingPerWealth, underworld.PursuitPay = 1, 1, 100_000_000
	courts := b.Afterlife.Realm("ten_courts")
	courts.DefaultPursuit().Paid = true
	// No Offer breaks the first capped batch of 30 years: rebirth is first offered in year 31 (ADR 0022).
	courts.Moves, courts.Rebirth = nil, content.RebirthOffer{After: 31}
	client, setToken, stop := startServerWithContent(t, b)
	soul, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	setToken(soul.Msg.Token)
	start, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1900, Territory: "uk"}))
	if err != nil {
		t.Fatal(err)
	}
	id, v := start.Msg.Life.LifeId, start.Msg.Life

	// Never confirm deliberate atheism: it would dissolve the Soul.
	pick := func(d *pb.Decision) string {
		switch d.EventId {
		case "atheism_doubt":
			return "hold"
		case "atheism_confirm":
			return "retreat"
		}
		return d.Choices[0].Id
	}
	choose := func(choice string) {
		t.Helper()
		res, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{LifeId: id, DecisionNo: v.DecisionNo, ChoiceId: choice}))
		if err != nil {
			t.Fatalf("choose %q in stage %s: %v", choice, v.Stage, err)
		}
		v = res.Msg.Life
	}
	seen := map[string]bool{}
	gated := false
	purchased := false
	for i := 0; i < 600 && !(v.Stage == "life" && v.LivesLived == 2); i++ {
		seen[v.Stage] = true
		switch v.Stage {
		case "judgment", "gate", "potion", "imprint":
			choice := v.Pending.Choices[0].Id
			if v.Stage == "gate" && v.Gate != nil && !v.Gate.Forced {
				count := 0
				for _, o := range v.Gate.Options {
					if o.GetId() != content.LineageGateID {
						count++
					}
				}
				if want := map[string]int{"low": 1, "middle": 2, "high": 3}[v.Gate.Grade]; count != want {
					t.Fatalf("a chosen Gate of grade %q offers %d options before the lineage offer, got %d", v.Gate.Grade, want, count)
				}
			}
			choose(choice)
			gated = gated || seen["gate"]
		case "afterlife":
			if v.Realm == nil || len(v.Realm.Stats) == 0 {
				t.Fatalf("the Afterlife view must carry its Realm: %+v", v)
			}
			if !purchased {
				cursor := v.DecisionNo
				request := &pb.AdvanceRequest{LifeId: id, DecisionNo: &cursor}
				batch, err := client.Advance(ctx, connect.NewRequest(request))
				if err != nil {
					t.Fatal(err)
				}
				// The first response could be lost after the batch was committed. The same
				// request must return those years without appending a second action. Imprint Book
				// notices are told once (the first answer recorded them), so the retry carries none.
				resend, err := client.Advance(ctx, connect.NewRequest(request))
				first := proto.Clone(batch.Msg).(*pb.AdvanceResponse)
				first.Life.Notices = nil
				if err != nil || len(resend.Msg.GetLife().GetNotices()) > 0 || !proto.Equal(first, resend.Msg) {
					t.Fatalf("retry changed or skipped the capped batch: %v", err)
				}
				v = batch.Msg.Life
				if v.GetAfterlifeMoney().GetCurrencyId() != "underworld" || len(batch.Msg.Years) != 30 {
					t.Fatalf("expected a capped Afterlife batch: %d years, %v ", len(batch.Msg.Years), v.GetAfterlifeMoney())
				}
				displayed := batch.Msg.Years[11]
				var bribe *pb.AfterlifeSpendOption
				for _, option := range displayed.GetAfterlifeSpending() {
					if option.GetId() == "bribe_guard" {
						bribe = option
					}
				}
				if displayed.GetYear() != 12 || v.GetYear() != 30 || bribe == nil || bribe.GetPrice() != 100_000_000 || !bribe.GetAffordable() {
					t.Fatalf("expected an affordable year-12 guard bribe quote in a batch ending at year 30: %v", bribe)
				}
				judge := func(y *pb.Year) *pb.AfterlifeSpendOption {
					for _, o := range y.GetAfterlifeSpending() {
						if o.GetId() == "bribe_judge" {
							return o
						}
					}
					return nil
				}
				if early := judge(batch.Msg.Years[0]); early == nil || early.GetAffordable() || !judge(displayed).GetAffordable() {
					t.Fatal("the Judge's quote must become affordable when the displayed year's income covers it")
				}
				before := displayed.GetAfterlifeMoney()
				choose(bribe.GetChoiceId())
				purchased = true
				if got := v.GetAfterlifeMoney().GetBalance(); v.GetYear() != displayed.GetYear() || got != before-100_000_000 {
					t.Fatalf("bribe charged the wrong year or amount: year %d, %d -> %d", v.GetYear(), before, got)
				}
				if len(v.GetAfterlifeDeeds()) != 1 || v.GetAfterlifeDeeds()[0].GetKind() != "bribery" {
					t.Fatalf("bribe did not record its Deed: %v", v.GetAfterlifeDeeds())
				}
				_, err = client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
					LifeId: id, DecisionNo: v.DecisionNo, ChoiceId: bribe.GetChoiceId(),
				}))
				if connect.CodeOf(err) != connect.CodeInvalidArgument {
					t.Fatalf("a quote can only be purchased once: %v", err)
				}
				reloaded, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: id}))
				if err != nil || reloaded.Msg.Life.DecisionNo != v.DecisionNo ||
					reloaded.Msg.Life.GetAfterlifeMoney().GetBalance() != v.GetAfterlifeMoney().GetBalance() {
					t.Fatalf("the rejected purchase changed the replayed Life: %v, %v", reloaded, err)
				}
			}
			// Play on to the rebirth Offer (ADR 0022) and accept it; every other Offer is declined.
			a, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: id}))
			if err != nil {
				t.Fatal(err)
			}
			v = a.Msg.Life
			if d := lastDecision(a.Msg); d != nil && v.Stage == "afterlife" {
				switch {
				case d.EventId == "offer:rebirth":
					choose("accept")
				case strings.HasPrefix(d.EventId, "offer:"):
					choose("decline")
				default:
					choose(pick(d))
				}
			}
		default: // life: play to the next card or the end of the Life
			a, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: id}))
			if err != nil {
				t.Fatal(err)
			}
			v = a.Msg.Life
			if d := lastDecision(a.Msg); d != nil && v.Stage == "life" {
				choose(pick(d))
			}
		}
	}
	if !purchased || v.GetAfterlifeMoney() != nil {
		t.Fatalf("expected an Afterlife purchase and no wallet at rebirth: purchased=%v, wallet=%v", purchased, v.GetAfterlifeMoney())
	}
	if deeds := v.GetAfterlifeDeeds(); len(deeds) != 1 || deeds[0].GetEventId() != "bribe_guard" {
		t.Fatalf("the completed Afterlife's Deed must be visible at rebirth: %v", deeds)
	}
	if v.Stage != "life" || v.LivesLived != 2 || !seen["judgment"] || !seen["afterlife"] || !seen["gate"] {
		t.Fatalf("the Soul must chain Life → Afterlife → Life, saw %v, ended in %q after %d Lives", seen, v.Stage, v.LivesLived)
	}
	if v.Status != pb.LifeStatus_LIFE_STATUS_RUNNING || v.BirthYear < 1850 || v.Legacy != nil {
		t.Fatalf("the next Life must be a fresh one: %+v", v)
	}

	// The chain survives a server restart.
	stop()
	client, setToken, stop = startServerWithContent(t, b)
	defer stop()
	setToken(soul.Msg.Token)
	after, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: id}))
	if err != nil {
		t.Fatalf("the Soul could not be rebuilt after restart: %v", err)
	}
	if !sameView(v, after.Msg.Life) || after.Msg.Life.Stage != v.Stage || after.Msg.Life.LivesLived != v.LivesLived ||
		len(after.Msg.Life.Imprints) != len(v.Imprints) {
		t.Fatalf("rebuilt Soul differs from before the restart:\n%v\n%v", v, after.Msg.Life)
	}

	// The Cycle map reads the two Lives from the saved row: the UK birth of 1900 and the Ten Courts reached.
	cmap, err := client.GetCycleMap(ctx, connect.NewRequest(&pb.GetCycleMapRequest{LifeId: id}))
	if err != nil {
		t.Fatal(err)
	}
	cells := map[string][]int32{}
	for _, row := range cmap.Msg.Territories {
		cells[row.Id] = row.Lives
	}
	courtsReached := int32(0)
	for _, c := range cmap.Msg.Cosmologies {
		for _, r := range c.Realms {
			if r.Id == "ten_courts" {
				courtsReached = r.Count
			}
		}
	}
	if cmap.Msg.Lives != 2 || cells["uk"][1] < 1 || courtsReached != 1 || cmap.Msg.Rarest == "" ||
		cells[cmap.Msg.RarestTerritory][cmap.Msg.RarestPeriod] != 0 {
		t.Fatalf("the Cycle map must show both Lives, the 1900 UK birth, the Ten Courts and an unmet rarest cell: %v", cmap.Msg)
	}

	share, err := client.CreateLifeShare(ctx, connect.NewRequest(&pb.CreateLifeShareRequest{
		LifeId: id, LifeNo: 2, DisplayedYear: &v.Year,
	}))
	if err != nil {
		t.Fatal(err)
	}
	setToken("")
	shared, err := client.GetSharedLife(ctx, connect.NewRequest(&pb.GetSharedLifeRequest{ShareId: share.Msg.ShareId}))
	if err != nil || shared.Msg.Chronicle.GetNo() != 2 || shared.Msg.Chronicle.GetBirthYear() != v.BirthYear ||
		!proto.Equal(shared.Msg.Chronicle.GetIdentity(), v.Identity) || shared.Msg.Replay.GetYear() != v.Year {
		t.Fatalf("share did not reproduce the selected second Life: %v, %v", shared, err)
	}
}

func TestCountryBirthAndReopenedLedger(t *testing.T) {
	ctx := context.Background()
	client, setToken, stop := startServer(t)
	defer stop()
	soul, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	setToken(soul.Msg.Token)

	// A country draws one of its own Territories; an unknown country is refused.
	for range 8 {
		res, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{Country: "vietnam"}))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(res.Msg.Life.Territory, "vietnam_") {
			t.Fatalf("country vietnam gave %v", res.Msg.Life.Territory)
		}
		dropSoul(t, ctx, client, res.Msg.Life.LifeId)
	}
	if _, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{Country: "atlantis"})); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("unknown country must be rejected, got: %v", err)
	}

	// A reopened Life returns the years already answered, and none that Advance returns again.
	for range 200 {
		start, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1950, Territory: "vietnam_south"}))
		if err != nil {
			t.Fatal(err)
		}
		id := start.Msg.Life.LifeId
		adv, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: id}))
		if err != nil {
			t.Fatal(err)
		}
		dec := lastDecision(adv.Msg)
		if dec == nil {
			dropSoul(t, ctx, client, id)
			continue
		}
		first := adv.Msg.Years
		got, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: id}))
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Msg.Years) != 0 {
			t.Fatalf("reopened at a card: %d years, want none (Advance returns them)", len(got.Msg.Years))
		}
		if _, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
			LifeId: id, DecisionNo: adv.Msg.Life.DecisionNo, ChoiceId: dec.Choices[0].Id})); err != nil {
			t.Fatal(err)
		}
		got, err = client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: id}))
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Msg.Years) != len(first) || got.Msg.Years[len(first)-1].Year != first[len(first)-1].Year {
			t.Fatalf("reopened after the card: %d years, want %d", len(got.Msg.Years), len(first))
		}
		return
	}
	t.Fatal("never reached a decision card")
}

// The daily Fate Lot: every player who draws today's lot is born in the same year and Territory, the one the public
// preview names, and the Soul keeps the day; a lot that also names a year is refused.
func TestDailyLotIsSharedBetweenPlayers(t *testing.T) {
	ctx := context.Background()
	client, setToken, stop := startServer(t)
	defer stop()
	lot, err := client.GetDailyLot(ctx, connect.NewRequest(&pb.GetDailyLotRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	var births []*pb.LifeView
	for range 2 {
		soul, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
		if err != nil {
			t.Fatal(err)
		}
		setToken(soul.Msg.Token)
		res, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{DailyLot: true}))
		if err != nil {
			t.Fatal(err)
		}
		births = append(births, res.Msg.Life)
	}
	for _, b := range births {
		if b.BirthYear != lot.Msg.BirthYear || b.TerritoryName != lot.Msg.TerritoryName || b.LotDay != lot.Msg.Day {
			t.Fatalf("a lot birth %d %q (day %q) differs from the preview %v", b.BirthYear, b.TerritoryName, b.LotDay, lot.Msg)
		}
	}
	if births[0].Identity.GetName() != births[1].Identity.GetName() {
		t.Errorf("two players drew different people from the same lot: %q, %q", births[0].Identity.GetName(), births[1].Identity.GetName())
	}
	reopened, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: births[1].LifeId}))
	if err != nil || reopened.Msg.Life.LotDay != lot.Msg.Day {
		t.Fatalf("the reopened Soul lost its lot day: %v", err)
	}
	if _, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{DailyLot: true, BirthYear: 1900})); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("a lot with a chosen year must be refused, got %v", err)
	}
}

// "What if": after a few answers, the turning points name answered cards with other choices, and a branch taken at one
// is a new Soul (marked as a branch) that stands on the same card's other answer, while the original is untouched.
func TestTurningPointBranchesIntoANewSoul(t *testing.T) {
	ctx := context.Background()
	client, setToken, stop := startServer(t)
	defer stop()
	soul, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	setToken(soul.Msg.Token)
	var lifeID string
	answered := 0
	for tries := 0; answered < 4 && tries < 20; tries++ {
		start, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1950, Territory: "uk"}))
		if err != nil {
			t.Fatal(err)
		}
		lifeID, answered = start.Msg.Life.LifeId, 0
		for range 40 {
			adv, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: lifeID}))
			if err != nil {
				t.Fatal(err)
			}
			d := lastDecision(adv.Msg)
			if d == nil || adv.Msg.Life.Stage != "life" {
				break
			}
			if _, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
				LifeId: lifeID, DecisionNo: adv.Msg.Life.DecisionNo, ChoiceId: d.Choices[0].Id,
			})); err != nil {
				t.Fatal(err)
			}
			if answered++; answered >= 4 {
				break
			}
		}
		if answered < 4 {
			dropSoul(t, ctx, client, lifeID)
		}
	}
	points, err := client.GetTurningPoints(ctx, connect.NewRequest(&pb.GetTurningPointsRequest{LifeId: lifeID}))
	if err != nil || len(points.Msg.Points) == 0 || len(points.Msg.Points) > 3 {
		t.Fatalf("want one to three turning points after four answers: %v %v", points, err)
	}
	p := points.Msg.Points[0]
	branch, err := client.BranchSoul(ctx, connect.NewRequest(&pb.BranchSoulRequest{LifeId: lifeID, Action: p.Action, ChoiceId: p.Others[0].Id}))
	if err != nil {
		t.Fatal(err)
	}
	if branch.Msg.Life.LifeId == lifeID {
		t.Fatal("the branch must be a new Soul")
	}
	list, err := client.ListSouls(ctx, connect.NewRequest(&pb.ListSoulsRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range list.Msg.Souls {
		if (s.LifeId == branch.Msg.Life.LifeId) != s.Branch {
			t.Errorf("only the branch is marked as one: %v", s)
		}
	}
	if _, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: branch.Msg.Life.LifeId})); err != nil {
		t.Errorf("the branch does not reopen: %v", err)
	}
	if _, err := client.BranchSoul(ctx, connect.NewRequest(&pb.BranchSoulRequest{LifeId: lifeID, Action: p.Action, ChoiceId: "not-a-choice"})); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("a choice the card does not have must be refused, got %v", err)
	}
}
