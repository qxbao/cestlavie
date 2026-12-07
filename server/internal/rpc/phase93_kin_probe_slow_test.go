//go:build slow

// Loại đầu vào: tài khoản chưa có Linh hồn khác, Linh hồn đang chơi có hậu duệ, Linh hồn Tan biến còn hậu duệ từ Kiếp trước, Linh hồn An trú còn hậu duệ

package rpc_test

import (
	"io/fs"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
)

const kinFamilyCard = `
- id: phase93_family
  status: draft
  title: Một mái nhà
  text: Bạn nghĩ đến gia đình và niềm tin của mình.
  when: age >= 18
  weight: 1
  once: true
  choices:
    - id: family
      label: Lập gia đình
      outcomes:
        - weight: 1
          text: Hai người dọn về chung một nhà.
          figures: [{role: spouse, attachment: 80}]
    - id: confirm
      label: Xác nhận từ bỏ tôn giáo
      outcomes:
        - weight: 1
          text: Bạn quyết định sống không theo tôn giáo.
          atheism: true
    - id: continue
      label: Để sau
      outcomes:
        - weight: 1
          text: Bạn gác chuyện ấy lại.
`

type kinFixtureFS struct{ fs.FS }

func (f kinFixtureFS) ReadFile(name string) ([]byte, error) {
	raw, err := fs.ReadFile(f.FS, name)
	if err == nil && name == "events/familiar.yml" {
		raw = append(raw, kinFamilyCard...)
	}
	return raw, err
}

func TestPhase93ClosedSouls(t *testing.T) {
	// The arrival milestone card is queued by id, so its file is left out with the rest of the Afterlife cards.
	bundle, err := content.Load(kinFixtureFS{contentWithout(t, "events/afterlife_milestones.yml")})
	if err != nil {
		t.Fatal(err)
	}
	const territory, born, died, reborn = "usa", 1950, 1972, 1975
	const realm = "ten_courts"
	const lifeAnomaly, afterlifeAnomaly = "anomaly_familiar_stranger", "anomaly_familiar_voice"
	place := bundle.World.Territory(territory)
	for year := born; year <= 2010; year++ {
		place.At(year).Mortality = content.NewMortality(0, 0, 0)
	}
	place.At(died).Mortality = content.NewMortality(1, 1, 1)
	place.At(reborn + (died - born)).Mortality = content.NewMortality(1, 1, 1)
	afterlifeCard := *bundle.Event(afterlifeAnomaly)
	afterlifeCard.Realms = []string{realm}
	family, stranger := bundle.Event("phase93_family"), bundle.Event(lifeAnomaly)
	// KeepDraws also empties the defining (major) cards, which Events alone does not hold: a male Life born in 1950
	// was drafted in 1969, and the service confinement held the family card back until after the fixed death year.
	bundle.KeepDraws(func(*content.Event) bool { return false })
	bundle.Events = []*content.Event{family, stranger, &afterlifeCard}
	bundle.Occupations, bundle.Afterlife.Roles = nil, nil
	bundle.Life.EventChance = 1
	// A Life born in 1950 has its children after contraception is common, so the modern chance is the one that counts.
	// The silent birth, not the unplanned-pregnancy card (ADR 0037), which this trimmed card set does not hold.
	bundle.Life.Figures.ChildChance, bundle.Life.Figures.ChildChanceModern, bundle.Life.Figures.MaxChildren = 1, 1, 1
	bundle.Life.Figures.Unplanned = nil
	bundle.Afterlife.Cycle.Familiar.Chance, bundle.Afterlife.Cycle.Familiar.Age = 1, [2]int{9, 9}
	bundle.Afterlife.Cycle.Rebirth.Chance = 1
	bundle.Afterlife.Judgments = []*content.Judgment{{
		Cosmology: "underworld", Faiths: content.FaithIDs,
		Rules: []content.JudgmentRule{{Realm: realm, Text: "Phiên xử đã xong."}},
	}}
	court := bundle.Afterlife.Realm(realm)
	// Rebirth is offered from the second year and Abiding from the sixth (ADR 0022), so the familiar encounter of the
	// first year is the first card.
	court.Pursuits = []content.RealmPursuit{{ID: "wait", Name: "Chờ đợi", Default: true}}
	court.Moves, court.Rebirth = nil, content.RebirthOffer{After: 2}
	court.Abide, court.AbideText = &content.AbideOffer{Label: "An trú", After: 5}, "Bạn ở lại mãi mãi."
	court.Gate = []content.GateOption{{
		ID: "nearby", Label: "Về vùng đất cũ", Years: [2]int{reborn, reborn}, Territories: []string{territory},
	}}
	bundle.Afterlife.Cosmology("underworld").Money.FuneralEndowment = 1_000_000

	client, setToken, stop := startServerWithContent(t, bundle)
	defer stop()
	for _, tc := range []struct {
		name, otherStage string
		wantKin          bool
	}{
		{"NoOtherSoul", "", false},
		{"RunningSoulWithDescendants", "afterlife", true},
		{"DissolvedSoulWithDescendantsFromPreviousLife", "dissolved", false},
		{"AbidingSoulWithDescendants", "abiding", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			account, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
			if err != nil {
				t.Fatal(err)
			}
			setToken(account.Msg.Token)
			advance := func(v *pb.LifeView) *pb.AdvanceResponse {
				t.Helper()
				cursor := v.GetDecisionNo()
				a, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: v.GetLifeId(), DecisionNo: &cursor}))
				if err != nil {
					t.Fatal(err)
				}
				return a.Msg
			}
			choose := func(v *pb.LifeView, choice string) *pb.LifeView {
				t.Helper()
				c, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
					LifeId: v.GetLifeId(), DecisionNo: v.GetDecisionNo(), ChoiceId: choice,
				}))
				if err != nil {
					t.Fatalf("Choose %s in %s: %v", choice, v.GetStage(), err)
				}
				return c.Msg.GetLife()
			}
			// take plays the Afterlife on until the Offer of that key comes and accepts it, declining the others.
			take := func(v *pb.LifeView, key string) *pb.LifeView {
				t.Helper()
				for range 40 {
					if v.GetStage() != "afterlife" {
						return v
					}
					a := advance(v) // the card of the year comes with the years (a pending one is returned again)
					v = a.GetLife()
					d := lastDecision(a)
					if d == nil || v.GetStage() != "afterlife" {
						continue
					}
					switch {
					case d.GetEventId() == "offer:"+key:
						return choose(v, "accept")
					case strings.HasPrefix(d.GetEventId(), "offer:"):
						v = choose(v, "decline")
					default:
						v = choose(v, d.GetChoices()[0].GetId())
					}
				}
				t.Fatalf("the Offer %q never came", key)
				return v
			}
			start := func() *pb.LifeView {
				t.Helper()
				s, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{Territory: territory, BirthYear: born}))
				if err != nil {
					t.Fatal(err)
				}
				return s.Msg.GetLife()
			}
			playToDeath := func(v *pb.LifeView, familyChoice string) (*pb.LifeView, bool) {
				t.Helper()
				var met, sawFamilyCard bool
				for round := 0; round < 8 && v.GetStage() == "life"; round++ {
					a := advance(v)
					v = a.GetLife()
					card := lastDecision(a)
					if card == nil || v.GetStage() != "life" {
						continue
					}
					option := card.Choices[0].GetId()
					switch card.GetEventId() {
					case "phase93_family":
						sawFamilyCard, option = true, familyChoice
					case lifeAnomaly:
						met = true
					}
					v = choose(v, option)
				}
				if v.GetStage() != "judgment" || !sawFamilyCard {
					t.Fatalf("expected the family decision and Judgment, got stage %s, family %t", v.GetStage(), sawFamilyCard)
				}
				return v, met
			}
			if tc.otherStage != "" {
				other, _ := playToDeath(start(), "family")
				other = choose(other, other.GetPending().GetChoices()[0].GetId())
				if other.GetHeirs() == 0 {
					t.Fatal("the other Soul must have living descendants")
				}
				switch tc.otherStage {
				case "abiding":
					other = take(other, "abide")
				case "dissolved":
					other = take(other, "rebirth")
					for steps := 0; steps < 4 && other.GetStage() != "life"; steps++ {
						options := other.GetPending().GetChoices()
						if len(options) == 0 {
							t.Fatalf("expected a choice on the way to rebirth at stage %s", other.GetStage())
						}
						other = choose(other, options[0].GetId())
					}
					if other.GetLivesLived() != 2 || other.GetBirthYear() != reborn {
						t.Fatalf("expected a second Life born in %d, got %s/%d", reborn, other.GetStage(), other.GetBirthYear())
					}
					other, _ = playToDeath(other, "confirm")
					other = choose(other, other.GetPending().GetChoices()[0].GetId())
				}
				if other.GetStage() != tc.otherStage {
					t.Fatalf("the other Soul must reach %s, got %s", tc.otherStage, other.GetStage())
				}
			}
			observer, metDuringLife := playToDeath(start(), "continue")
			if metDuringLife && !tc.wantKin {
				t.Errorf("met a familiar Soul during Life with no eligible other Soul (%s)", tc.name)
			}
			observer = choose(observer, observer.GetPending().GetChoices()[0].GetId())
			a := advance(observer)
			observer = a.GetLife()
			card := lastDecision(a)
			if met := card.GetEventId() == afterlifeAnomaly; met != tc.wantKin {
				t.Errorf("Afterlife familiar encounter = %t, want %t", met, tc.wantKin)
			}
			if card != nil && observer.GetStage() == "afterlife" {
				observer = choose(observer, card.Choices[0].GetId())
			}
			gate := take(observer, "rebirth").GetGate()
			if gate == nil || gate.GetForced() {
				t.Fatalf("expected a chosen Rebirth Gate, got %v", gate)
			}
			offersLineage := slices.ContainsFunc(gate.GetOptions(), func(o *pb.GateOption) bool {
				return o.GetId() == content.LineageGateID
			})
			if offersLineage != tc.wantKin {
				t.Errorf("Rebirth Gate offers the other Soul's lineage = %t, want %t", offersLineage, tc.wantKin)
			}
		})
	}
}
