//go:build slow

package rpc_test

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
)

const deviceToken = "0123456789abcdef0123456789abcdef-device"

// A guest account is its device token: it keeps many Souls across a server restart, the player can start
// another Soul or continue an unfinished one, and another device never sees them.
func TestAccountKeepsManySoulsAcrossRestarts(t *testing.T) {
	ctx := context.Background()
	client, setToken, stop := startServer(t)
	if _, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{DeviceToken: "short"})); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("a guessable device token must be refused, got %v", err)
	}
	acc, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{DeviceToken: deviceToken}))
	if err != nil || acc.Msg.Token != deviceToken {
		t.Fatalf("the device token is the account token: %v %v", acc, err)
	}
	setToken(deviceToken)
	var ids []string
	var lastCursor int32
	for _, year := range []int32{1900, 1950} {
		s, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: year, Territory: "uk"}))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, s.Msg.Life.LifeId)
		lastCursor = s.Msg.Life.DecisionNo
	}
	stop()

	client, setToken, stop = startServer(t)
	defer stop()
	again, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{DeviceToken: deviceToken}))
	if err != nil || again.Msg.SoulId != acc.Msg.SoulId {
		t.Fatalf("the same device token must reach the same account: %v %v", again, err)
	}
	setToken(deviceToken)
	list, err := client.ListSouls(ctx, connect.NewRequest(&pb.ListSoulsRequest{}))
	if err != nil || len(list.Msg.Souls) != 2 || list.Msg.Souls[0].LifeId != ids[0] || list.Msg.Souls[1].LifeId != ids[1] {
		t.Fatalf("both Souls must still be listed after a restart: %v %v", list, err)
	}
	if s := list.Msg.Souls[1]; s.Status != "running" || s.BirthYear != 1950 || s.TerritoryName == "" {
		t.Fatalf("the list must describe each Soul: %+v", s)
	}
	if cont, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: ids[0]})); err != nil || cont.Msg.Life.BirthYear != 1900 {
		t.Fatalf("an unfinished Soul can be continued: %v %v", cont, err)
	}
	second, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: ids[1]}))
	if err != nil || lastCursor == 0 || second.Msg.Life.DecisionNo != lastCursor || second.Msg.Life.Age != 0 {
		t.Fatalf("the second Soul's first Life should resume with its birth input and without advancing: %v %v", second, err)
	}

	other, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{DeviceToken: strings.Repeat("x", 40)}))
	if err != nil {
		t.Fatal(err)
	}
	setToken(other.Msg.Token)
	if l, _ := client.ListSouls(ctx, connect.NewRequest(&pb.ListSoulsRequest{})); len(l.Msg.Souls) != 0 {
		t.Fatalf("another device must not see these Souls: %v", l)
	}
	if _, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: ids[0]})); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("another account's Soul must not be reachable, got %v", err)
	}

	t.Run("closed Souls with living descendants are ineligible", func(t *testing.T) {
		pool, err := pgxpool.New(ctx, dsn)
		if err != nil {
			t.Fatal(err)
		}
		defer pool.Close()
		// A closed Soul can still have descendants in its last saved snapshot.
		const snapshot = `{"lineage":{"territory":"uk","year":1950,"living":3}}`
		for i, status := range []string{"dissolved", "abided"} {
			if _, err := pool.Exec(ctx, "UPDATE lives SET status = $1, snapshot = $2::jsonb WHERE id::text = $3", status, snapshot, ids[i]); err != nil {
				t.Fatal(err)
			}
		}
		setToken(deviceToken)
		start, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 2000, Territory: "uk"}))
		if err != nil {
			t.Fatal(err)
		}
		if start.Msg.Life.DecisionNo != 0 {
			t.Fatalf("an account with only closed Souls has no eligible birth Kin: %v", start.Msg.Life.DecisionNo)
		}
	})
}

func TestKinClosesBetweenBatches(t *testing.T) {
	ctx := t.Context()
	bundle, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	const territory, born, dies, realm = "usa", 1950, 1954, "ten_courts"
	for year := born; year < dies; year++ {
		bundle.World.Territory(territory).At(year).Mortality = content.NewMortality(0, 0, 0)
	}
	bundle.World.Territory(territory).At(dies).Mortality = content.NewMortality(1, 1, 1)
	bundle.Occupations, bundle.Afterlife.Roles = nil, nil
	bundle.Life.EventChance = 1
	bundle.Afterlife.Cycle.Familiar = content.Familiar{Age: [2]int{1, 1}, Chance: 1}
	bundle.Afterlife.Cycle.Rebirth.Chance = 1
	bundle.Events = []*content.Event{bundle.Event("anomaly_familiar_stranger")}
	bundle.Afterlife.Judgments = []*content.Judgment{{
		Cosmology: "underworld", Faiths: content.FaithIDs,
		Rules: []content.JudgmentRule{{Realm: realm}},
	}}
	court := bundle.Afterlife.Realm(realm)
	court.Pursuits = []content.RealmPursuit{{ID: "wait", Default: true}}
	court.Moves, court.Abide, court.Rebirth = nil, nil, content.RebirthOffer{After: 1} // rebirth is offered in the first year
	court.Gate = []content.GateOption{{ID: "nearby", Years: [2]int{1960, 1960}, Territories: []string{territory}}}
	client, setToken, stop := startServerWithContent(t, bundle)
	defer stop()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	for _, tc := range []struct {
		status      string
		closeAtGate bool
	}{{"dissolved", false}, {"abided", true}} {
		t.Run(tc.status, func(t *testing.T) {
			guest, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
			if err != nil {
				t.Fatal(err)
			}
			setToken(guest.Msg.Token)
			start := func() *pb.LifeView {
				t.Helper()
				started, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: born, Territory: territory}))
				if err != nil {
					t.Fatal(err)
				}
				return started.Msg.Life
			}
			other := start()
			const lineage = `{"lineage":{"territory":"usa","year":1954,"living":3}}`
			setOther := func(status string) {
				t.Helper()
				if _, err := pool.Exec(ctx, "UPDATE lives SET status = $1, snapshot = $2::jsonb WHERE id::text = $3", status, lineage, other.LifeId); err != nil {
					t.Fatal(err)
				}
			}
			setOther("running")
			observer := start()
			if !tc.closeAtGate {
				setOther(tc.status)
			}
			advance := func(v *pb.LifeView) *pb.AdvanceResponse {
				t.Helper()
				batch, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: v.LifeId, DecisionNo: &v.DecisionNo}))
				if err != nil {
					t.Fatal(err)
				}
				return batch.Msg
			}
			choose := func(v *pb.LifeView, choice string) *pb.LifeView {
				t.Helper()
				chosen, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{LifeId: v.LifeId, DecisionNo: v.DecisionNo, ChoiceId: choice}))
				if err != nil {
					t.Fatal(err)
				}
				return chosen.Msg.Life
			}
			batch := advance(observer)
			if retry := advance(observer); !proto.Equal(withoutNotices(batch), withoutNotices(retry)) {
				t.Fatal("retry did not return the same batch after the Kin update")
			}
			observer = batch.Life
			if tc.closeAtGate {
				if card := lastDecision(batch); card.GetEventId() != "anomaly_familiar_stranger" {
					t.Fatalf("expected a familiar encounter while the other Soul was open: %v", card)
				}
				observer = choose(observer, "greet")
				observer = advance(observer).Life
			}
			if observer.Stage != "judgment" {
				t.Fatalf("expected Judgment without any further familiar encounter: %v", observer.Pending)
			}
			observer = choose(observer, "continue")
			if tc.closeAtGate {
				setOther(tc.status)
			}
			var gate *pb.LifeView
			for range 5 { // the arrival card may come first; then the rebirth Offer of the first year
				offered := advance(observer)
				card := lastDecision(offered)
				if card.GetEventId() == "offer:rebirth" {
					gate = choose(offered.Life, "accept")
					break
				}
				if card == nil {
					t.Fatal("the Afterlife ran on without the rebirth Offer")
				}
				observer = choose(offered.Life, card.GetChoices()[0].GetId())
			}
			if gate == nil {
				t.Fatal("the rebirth Offer never came")
			}
			g := gate.GetGate()
			if g == nil || g.Forced || slices.ContainsFunc(g.Options, func(o *pb.GateOption) bool { return o.Id == content.LineageGateID }) {
				t.Fatalf("expected a chosen Gate without the closed Soul's lineage: %v", g)
			}
			choose(gate, "nearby") // replay must reach the same Gate after the recorded Kin update
		})
	}
}

// atheismCards is the fixture catalogue of TestDissolvedSoulEntersTheChronicle (ADR 0014): a doubt in youth that
// leads to the atheism card.
const atheismCards = `- id: fx_atheism_doubt
  status: draft
  title: Nỗi hoài nghi
  text: Có lẽ sau cái chết chẳng còn gì cả.
  when: age >= 18 && age <= 30
  once: true
  weight: 50
  choices:
    - id: ponder
      label: Theo đuổi nỗi hoài nghi
      outcomes:
        - { weight: 1, text: Câu hỏi ấy bám riết không buông., then: fx_atheism_confirm }
- id: fx_atheism_confirm
  status: draft
  title: Từ bỏ mọi đức tin
  text: Bạn chắc chứ?
  when: "false"
  weight: 1
  choices:
    - id: confirm
      label: Tôi chắc chắn
      outcomes:
        - { weight: 1, text: Bạn buông bỏ mọi đức tin., atheism: true }
`

// atheismFixture is the shipped rules with atheismCards as the whole catalogue of random draws, so (almost) every
// Life confirms atheism, however much shipped content dilutes the shipped atheism card.
func atheismFixture(t *testing.T) *content.Bundle {
	t.Helper()
	files := contentWithout(t, "events/milestones.yml", "events/afterlife_milestones.yml").(fstest.MapFS)
	files["events/fx_atheism.yml"] = &fstest.MapFile{Data: []byte(atheismCards)}
	b, err := content.Load(files)
	if err != nil {
		t.Fatal(err)
	}
	b.KeepDraws(func(e *content.Event) bool { return strings.HasPrefix(e.ID, "fx_") })
	b.Moments, b.AfterlifeMoments = nil, nil
	return b
}

// Dissolution closes a Soul; it then enters the Chronicle with the record of its Life and takes no more
// actions.
func TestDissolvedSoulEntersTheChronicle(t *testing.T) {
	ctx := context.Background()
	client, setToken, stop := startServerWithContent(t, atheismFixture(t))
	defer stop()
	acc, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{DeviceToken: strings.Repeat("c", 40)}))
	if err != nil {
		t.Fatal(err)
	}
	setToken(acc.Msg.Token)
	if c, err := client.GetChronicle(ctx, connect.NewRequest(&pb.GetChronicleRequest{})); err != nil || len(c.Msg.Souls) != 0 {
		t.Fatalf("a new account has an empty Chronicle: %v %v", c, err)
	}

	pick := func(d *pb.Decision) string { // confirm deliberate atheism whenever it is offered
		switch d.EventId {
		case "fx_atheism_doubt":
			return "ponder"
		case "fx_atheism_confirm":
			return "confirm"
		}
		return d.Choices[0].Id
	}
	var dissolved *pb.LifeView
	for try := 0; try < 60 && dissolved == nil; try++ {
		s, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 2000, Territory: "vietnam_south"}))
		if err != nil {
			t.Fatal(err)
		}
		id, v := s.Msg.Life.LifeId, s.Msg.Life
		for i := 0; i < 200 && v.Stage == "life"; i++ {
			a, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: id}))
			if err != nil {
				t.Fatal(err)
			}
			v = a.Msg.Life
			if d := lastDecision(a.Msg); d != nil && v.Stage == "life" {
				c, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{LifeId: id, DecisionNo: v.DecisionNo, ChoiceId: pick(d)}))
				if err != nil {
					t.Fatal(err)
				}
				v = c.Msg.Life
			}
		}
		if v.Stage != "judgment" || v.Judgment == nil || !v.Judgment.Dissolution {
			continue
		}
		c, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{LifeId: id, DecisionNo: v.DecisionNo, ChoiceId: v.Pending.Choices[0].Id}))
		if err != nil {
			t.Fatal(err)
		}
		dissolved = c.Msg.Life
		if dissolved.Status != pb.LifeStatus_LIFE_STATUS_DISSOLVED {
			t.Fatalf("Dissolution must end the Soul, got %v", dissolved.Status)
		}
	}
	if dissolved == nil {
		t.Fatal("no Life dissolved in 60 tries")
	}
	if _, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{LifeId: dissolved.LifeId, DecisionNo: dissolved.DecisionNo, ChoiceId: "x"})); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("a closed Soul takes no more actions, got %v", err)
	}
	chron, err := client.GetChronicle(ctx, connect.NewRequest(&pb.GetChronicleRequest{}))
	if err != nil || len(chron.Msg.Souls) != 1 {
		t.Fatalf("the dissolved Soul must be in the Chronicle: %v %v", chron, err)
	}
	cs := chron.Msg.Souls[0]
	if cs.LifeId != dissolved.LifeId || cs.Status != "dissolved" || len(cs.Lives) != 1 {
		t.Fatalf("one closed Soul with one Life expected, got %+v", cs)
	}
	if l := cs.Lives[0]; l.Ending != "dissolved" || l.Faith == "" || l.Legacy == nil || l.TerritoryName == "" || l.BirthYear < 1990 {
		t.Fatalf("the Life's record is incomplete: %+v", l)
	}
}
