package engine_test

import (
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

func checkMigrantJudgment(t *testing.T, c *content.Bundle) {
	t.Helper()
	birth := engine.Birth{Year: 1955, Territory: "vietnam_south"}
	log := []string{"watch", "scholar", "second", "mother", "first", "job_decline", "money:decline", "job_decline", "first", "migration_boat_go"}
	soul, err := engine.ReplaySoul(c, 1284, birth, log)
	if err != nil {
		t.Fatal(err)
	}
	life := soul.Life()
	if life.Residence().Territory != "usa" || life.Origin().Faith != "none" || life.Faith() != "none" || life.Atheist() {
		t.Fatal("the replay must reach the USA with no religion and no deliberate atheism")
	}
	for soul.Stage() == engine.StageLife { // live on, taking the first option, until Judgment
		soul.Advance()
		if p := soul.Pending(); p != nil && soul.Stage() == engine.StageLife {
			if _, err := soul.Choose(p.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if v := soul.Verdict(); v == nil || v.Cosmology != "underworld" || v.Dissolution {
		t.Fatalf("Judgment after migration = %+v, want the Underworld", v)
	}
}

func checkMigrantOccupation(t *testing.T, c *content.Bundle) {
	t.Helper()
	birth := engine.Birth{Year: 1955, Territory: "vietnam_south"}
	log := []string{"tell", "copy", "second", "hero", "father", "second", "job:rice_farmer", "not_now", "money:borrow:modern_credit", "money:flight", "first", "first"}
	const move = "migration_boat_go"
	soul, err := engine.ReplaySoulBeforeChoice(c, 2951, birth, log, move)
	if err != nil {
		t.Fatal(err)
	}
	if work := soul.Life().Occupation(); work.ID != "rice_farmer" || work.Rank != "lead" {
		t.Fatalf("Occupation before departure = %+v, want lead rice farmer", work)
	}
	if _, err := soul.Choose(move); err != nil {
		t.Fatal(err)
	}
	life := soul.Life()
	if life.Residence().Territory != "usa" || life.Occupation().ID != "" {
		t.Fatalf("after departure: Residence %+v, Occupation %+v, want USA and unemployed", life.Residence(), life.Occupation())
	}
	if years := soul.Advance(); len(years) == 0 || years[0].Work.Occupation != "" || years[0].Money.YearlyIncome >= 29950 {
		t.Fatalf("the old rice-farming wage must stop in the first year in the USA")
	}
}

func goldenMigration(t *testing.T, c *content.Bundle) map[string]any {
	t.Helper()
	t.Run("migrant Judgment", func(t *testing.T) { checkMigrantJudgment(t, c) })
	t.Run("migrant Occupation", func(t *testing.T) { checkMigrantOccupation(t, c) })
	result := map[string]any{}
	for _, route := range []struct {
		card, choice, destination string
		birth                     engine.Birth
		seed                      uint64
		until                     int
	}{
		{"migration_1954", "migration_1954_go", "vietnam_south", engine.Birth{Year: 1930, Territory: "vietnam_north"}, 89, 1962},
		{"migration_boat_departure", "migration_boat_go", "vietnam_south", engine.Birth{Year: 1955, Territory: "vietnam_south"}, 39, 1989},
	} {
		soul, err := engine.StartSoul(c, route.seed, route.birth)
		if err != nil {
			t.Fatal(err)
		}
		var log []string
		var history []string
		var outcome []engine.Entry
		var movedIn int
		observe := func(year int, id string) {
			if movedIn == 0 || year <= movedIn {
				return
			}
			if card := c.Event(id); card != nil && card.Brief != "" {
				if !card.InBucket(route.destination, year) {
					t.Fatalf("after migrating in %d, saw %s from %s in %d", movedIn, id, card.Brief, year)
				}
				history = append(history, id)
			}
		}
		for soul.Stage() == engine.StageLife && soul.Life().Year() <= route.until {
			for _, y := range soul.Advance() {
				for _, entry := range y.Entries {
					observe(y.Year, entry.EventID)
				}
				if y.Decision == nil || y.Year > route.until {
					continue
				}
				d := y.Decision
				observe(y.Year, d.EventID)
				choice := d.Choices[0].ID
				if d.EventID == route.card {
					i := slices.IndexFunc(d.Choices, func(ch engine.ChoiceOption) bool { return ch.ID == route.choice })
					if i < 0 {
						t.Fatalf("missing migration choice %q on %q", route.choice, route.card)
					}
					choice = route.choice
					if route.birth.Territory == route.destination && d.Choices[i].Risk != engine.RiskHigh {
						t.Fatalf("illegal route risk = %s, want %s", d.Choices[i].Risk, engine.RiskHigh)
					}
				} else if strings.HasPrefix(d.EventID, "migration_") {
					choice = d.Choices[len(d.Choices)-1].ID
				}
				log = append(log, choice)
				entries, err := soul.Choose(choice)
				if err != nil {
					t.Fatal(err)
				}
				if d.EventID == route.card {
					outcome = entries
					if route.birth.Territory != route.destination {
						movedIn = y.Year
					} else if len(entries) != 1 || entries[0].MoneyChange >= 0 {
						t.Fatal("the failed voyage should cost Money")
					}
				}
			}
		}
		life := soul.Life()
		residence := life.Residence()
		if len(outcome) == 0 || residence.Territory != route.destination || life.Origin().Territory != route.birth.Territory ||
			movedIn != 0 && len(history) == 0 {
			t.Fatalf("%s outcome %v, Residence %+v, history %v", route.card, outcome, residence, history)
		}
		replay, err := engine.ReplaySoul(c, route.seed, route.birth, log)
		if err != nil {
			t.Fatal(err)
		}
		if replay.Life().Residence() != residence {
			t.Fatal("migration replay changed the Residence")
		}
		result[route.card] = map[string]any{
			"seed": route.seed, "birth_year": route.birth.Year, "origin": route.birth.Territory, "actions": log,
			"outcome": outcome, "residence": residence, "history_after_move": history,
		}
	}
	return result
}
