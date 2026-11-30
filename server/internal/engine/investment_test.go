package engine_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

func TestLifeInvestmentReplay(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	c.Investment.Assets = append(c.Investment.Assets, content.Asset{ID: "test_asset", Title: "Xe đạp", Price: .01})
	c.Investment.Businesses = append(c.Investment.Businesses, content.Business{ID: "test_business", Title: "Lò gạch", Price: .01})
	c.Investment.Habits = append(c.Investment.Habits, content.Habit{ID: "test_habit", Title: "Thuốc lá"})
	c.Investment.Spends = append(c.Investment.Spends, content.Spend{
		ID: "test_spend", Title: "Mua thuốc lá", Dark: true, Risk: "high", Deed: "trade", Habit: "test_habit", MaxPerYear: 1,
		Effects: content.Effects{Stats: map[string]int{content.StatHappiness: 5}},
	})
	c.Investment.Spends = append(c.Investment.Spends, content.Spend{ID: "test_move", Title: "Chuyển vào Nam", Price: .01, MoveTo: "vietnam_south", MaxPerYear: 1})
	birth := engine.Birth{Year: 1984, Territory: "vietnam_north"}
	const seed = 4
	life, err := engine.Start(c, seed, birth)
	if err != nil {
		t.Fatal(err)
	}
	// A child owns no money (ADR 0011): live to the age of leaving home, when the family's gift arrives.
	var played played
	played.live(t, life, 18)
	if life.Status() == engine.Dead || life.Money().Savings <= 0 {
		t.Fatalf("expected a Life with money of its own at 18, got %+v", life.Money())
	}
	year := life.Year() - 1
	dated := func(rest string) string { return fmt.Sprintf("invest:%d:%s", year, rest) }
	before := life.Money()
	action := dated("asset:test_asset")
	if _, err := life.Choose(action); err != nil {
		t.Fatal(err)
	}
	after := life.Investments()
	if len(after.Assets) != 1 || after.Assets[0].ID != "test_asset" || life.Money().Savings >= before.Savings || life.Money().NetWorth != before.NetWorth {
		t.Fatalf("buying an Asset should exchange savings for a holding: before %+v, after %+v, holdings %+v", before, life.Money(), after.Assets)
	}
	happiness := life.Stats().Happiness
	log := append(slices.Clone(played.log), action)
	for _, next := range []string{dated("business:test_business"), dated("finance:loan"), dated("spend:test_spend")} {
		if _, err := life.Choose(next); err != nil {
			t.Fatalf("%s: %v", next, err)
		}
		log = append(log, next)
	}
	after = life.Investments()
	if len(after.Businesses) != 1 || life.Money().Debt <= 0 || len(after.Habits) != 1 {
		t.Fatalf("expected the Business, loan and Habit to be recorded: %+v, debt %.2f", after, life.Money().Debt)
	}
	if _, err := life.Choose(log[len(log)-1]); err == nil {
		t.Fatal("the same spend should be unavailable a second time that year")
	}
	move := dated("spend:test_move")
	savings := life.Money().Savings
	if _, err := life.Choose(move); err != nil {
		t.Fatal(err)
	}
	log = append(log, move)
	if life.Residence().Territory != "vietnam_south" || life.Origin().Territory != "vietnam_north" || life.Money().Savings >= savings {
		t.Fatalf("paid move: Residence %+v, Origin %+v, savings %.2f", life.Residence(), life.Origin(), life.Money().Savings)
	}
	after = life.Investments()
	replay, err := engine.Replay(c, seed, birth, log)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replay.Investments(), after) || replay.Money() != life.Money() {
		t.Fatal("the dated investment action did not replay identically")
	}
	if replay.Residence() != life.Residence() {
		t.Fatal("the dated move did not replay the Residence")
	}
	lived := life.LifeHappiness()
	if !slices.Equal(lived, replay.LifeHappiness()) || lived[len(lived)-1] != int32(happiness+5) {
		t.Fatalf("the year's Happiness after spending must match live play and replay: want last %d, got %v and %v",
			happiness+5, lived, replay.LifeHappiness())
	}
	soul, err := engine.ReplaySoul(c, seed, birth, log)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(soul.Life().Investments(), after) {
		t.Fatal("the Soul did not replay its Life's investments")
	}
}

// goldenMortalInvestments plays the real catalogues and a historical loss card through the Soul API, on the seed
// the golden file recorded (with -update, the lowest seed that shows them).
func goldenMortalInvestments(t *testing.T, c *content.Bundle, recorded uint64) map[string]any {
	t.Helper()
	seed := goldenSeed(t, recorded, 1, 6000, "investments", func(seed uint64) bool {
		_, why := mortalInvestments(t, c, seed)
		return why == ""
	})
	out, why := mortalInvestments(t, c, seed)
	if why != "" {
		t.Fatalf("investments, seed %d: %s", seed, why)
	}
	return out
}

// mortalInvestments buys a plot, a Business on a loan and a dark spend in the early 1950s of northern Vietnam and
// loses the plot to the 1955 land reform. The reason is empty when the Life showed all of it.
func mortalInvestments(t *testing.T, c *content.Bundle, seed uint64) (map[string]any, string) {
	t.Helper()
	birth := engine.Birth{Year: 1932, Territory: "vietnam_north"}
	soul, err := engine.StartSoul(c, seed, birth)
	if err != nil {
		t.Fatal(err)
	}
	var log []string
	var checkpoints []engine.InvestmentView
	invested := false
	for soul.Stage() == engine.StageLife && soul.Life().Year() <= 1955 {
		years := soul.AdvanceWithSpending()
		if !invested {
			for _, y := range years {
				if y.Year < 1950 || y.Year >= 1955 || y.Investments == nil || y.Money.Debt > 0 {
					continue
				}
				var purchases []string
				var cashNeeded float64
				for _, id := range []string{"rice_field", "brick_kiln", "start_gambling"} {
					i := slices.IndexFunc(y.Investments.Options, func(option engine.SpendOption) bool {
						return option.ID == id && option.Affordable
					})
					if id == "brick_kiln" { // Businesses are no longer listed as purchases; the direct action stays for tools.
						purchases = append(purchases, fmt.Sprintf("invest:%d:business:brick_kiln", y.Year))
					} else if i >= 0 {
						purchases = append(purchases, y.Investments.Options[i].ChoiceID)
						cashNeeded += y.Investments.Options[i].Price
					}
				}
				if len(purchases) != 3 || y.Money.Savings < cashNeeded {
					continue
				}
				soul, err = engine.ReplaySoul(c, seed, birth, log)
				if err != nil {
					t.Fatal(err)
				}
				for i, action := range purchases {
					log = append(log, action)
					if _, err := soul.Choose(action); err != nil {
						// e.g. no financing for the kiln in this Life's year: the seed does not show the case.
						return nil, fmt.Sprintf("quoted action %q: %v", action, err)
					}
					if i == 1 {
						card := soul.Pending()
						j := slices.IndexFunc(card.Choices, func(choice engine.ChoiceOption) bool {
							return strings.HasSuffix(choice.ID, ":loan")
						})
						if j < 0 {
							return nil, "the Business card offered no loan"
						}
						log = append(log, card.Choices[j].ID)
						if _, err := soul.Choose(log[len(log)-1]); err != nil || soul.Life().Money().Debt <= 0 {
							t.Fatalf("financing did not create a debt: %v", err)
						}
					}
					snapshot := soul.Life().Investments()
					snapshot.Options = nil
					checkpoints = append(checkpoints, snapshot)
					replayed, err := engine.ReplaySoul(c, seed, birth, log)
					if err != nil || !reflect.DeepEqual(replayed.Life().Investments(), soul.Life().Investments()) ||
						replayed.Life().Money() != soul.Life().Money() {
						t.Fatalf("investment checkpoint %q did not replay: %v", action, err)
					}
				}
				if len(checkpoints[2].Habits) != 1 || checkpoints[2].Habits[0].ID != "gambling" ||
					!slices.ContainsFunc(soul.Life().Deeds(), func(deed engine.Deed) bool {
						return deed.Kind == "gambling" && deed.Year == y.Year
					}) {
					t.Fatal("the dark spend should record the gambling Habit and Deed")
				}
				invested = true
				break
			}
			if invested {
				continue
			}
		}
		if soul.Stage() != engine.StageLife {
			break
		}
		card := soul.Pending()
		if card == nil {
			break
		}
		action := card.Choices[0].ID
		log = append(log, action)
		entries, err := soul.Choose(action)
		if err != nil {
			t.Fatal(err)
		}
		if card.EventID != "land_reform_asset_loss" || soul.Life().Money().Year != 1955 {
			continue
		}
		if !invested || len(entries) != 1 || entries[0].MoneyChange >= 0 || len(soul.Life().Investments().Assets) != 0 {
			t.Fatalf("land reform should remove the owned plot: outcome %+v, holdings %+v", entries, soul.Life().Investments().Assets)
		}
		replayed, err := engine.ReplaySoul(c, seed, birth, log)
		if err != nil || !reflect.DeepEqual(replayed.Life().Investments(), soul.Life().Investments()) ||
			replayed.Life().Money() != soul.Life().Money() {
			t.Fatalf("historical land loss did not replay: %v", err)
		}
		return map[string]any{"seed": seed, "birth": birth, "actions": log, "checkpoints": checkpoints, "land_loss": entries[0]}, ""
	}
	return nil, "the Life never lost its land to reform in 1955"
}
