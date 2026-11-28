package engine_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// A Life that leaves by boat for the USA keeps the Judgment of its birth (a Life with no religion goes to the folk
// Underworld of its Territory of birth), and a job the USA does not offer ends with its wage at the departure.
func TestMigrantJudgmentAndOccupation(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	birth := engine.Birth{Year: 1950, Territory: "vietnam_south"}
	// migrate plays a Life with the first options (keeping its Faith) up to the boat card and leaves on it.
	migrate := func(seed uint64) (soul *engine.Soul, before engine.Money, job string, ok bool) {
		soul, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Error(err)
			return nil, before, "", false
		}
		for soul.Stage() == engine.StageLife {
			soul.Advance()
			p := soul.Pending()
			if p == nil || soul.Stage() != engine.StageLife {
				return nil, before, "", false
			}
			choice := p.Choices[0].ID
			switch p.EventID {
			case "fx_atheism_doubt":
				choice = "hold"
			case "fx_atheism_confirm":
				choice = "retreat"
			}
			if p.EventID == "fx_boat_departure" {
				before, job, choice = soul.Life().Money(), soul.Life().Occupation().ID, "fx_boat_go"
			}
			if _, err := soul.Choose(choice); err != nil {
				t.Error(err)
				return nil, before, "", false
			}
			if choice == "fx_boat_go" {
				return soul, before, job, soul.Life().Residence().Territory == "usa"
			}
		}
		return nil, before, "", false
	}

	t.Run("migrant Judgment", func(t *testing.T) {
		seed, ok := seedsearch.First(1, 300, func(seed uint64) bool {
			soul, _, _, ok := migrate(seed)
			return ok && soul.Life().Origin().Faith == "none"
		})
		if !ok {
			t.Fatal("no Life with no religion left for the USA")
		}
		soul, _, _, _ := migrate(seed)
		life := soul.Life()
		if life.Faith() != "none" || life.Atheist() {
			t.Fatal("the Life must reach the USA with no religion and no deliberate atheism")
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
	})
	t.Run("migrant Occupation", func(t *testing.T) {
		seed, ok := seedsearch.First(1, 300, func(seed uint64) bool {
			_, before, job, ok := migrate(seed)
			return ok && job == "rice_farmer" && before.IncomeRank > 50 // an Occupation the USA does not offer, paid above the median
		})
		if !ok {
			t.Fatal("no rice farmer left for the USA")
		}
		soul, before, _, _ := migrate(seed)
		life := soul.Life()
		if life.Residence().Territory != "usa" || life.Occupation().ID != "" {
			t.Fatalf("after departure: Residence %+v, Occupation %+v, want USA and unemployed", life.Residence(), life.Occupation())
		}
		if years := soul.Advance(); len(years) == 0 || years[0].Work.Occupation != "" || years[0].Money.IncomeRank >= before.IncomeRank {
			t.Fatalf("the old rice-farming wage (income rank %d) must stop in the first year in the USA", before.IncomeRank)
		}
	})
}

// migrationRoute is a historical migration card of the golden replay: the Life takes `choice` on `card`. A route
// out of the Territory of birth must land in `destination`; one that starts there must fail and cost Money.
type migrationRoute struct {
	card, choice, destination string
	birth                     engine.Birth
	until                     int
}

var migrationRoutes = []migrationRoute{
	{"migration_1954", "migration_1954_go", "vietnam_south", engine.Birth{Year: 1930, Territory: "vietnam_north"}, 1962},
	{"migration_boat_departure", "migration_boat_go", "vietnam_south", engine.Birth{Year: 1955, Territory: "vietnam_south"}, 1989},
}

// goldenMigration plays the historical migration routes on the shipped catalogue, each on the seed the golden file
// recorded for it (with -update, the lowest seed that shows the route).
func goldenMigration(t *testing.T, c *content.Bundle, recorded goldenRecord) map[string]any {
	t.Helper()
	result := map[string]any{}
	for _, route := range migrationRoutes {
		seed := goldenSeed(t, recorded.Migration[route.card].Seed, 1, 10000, "migration "+route.card, func(seed uint64) bool {
			_, why := playMigration(t, c, route, seed)
			return why == ""
		})
		out, why := playMigration(t, c, route, seed)
		if why != "" {
			t.Fatalf("migration %s, seed %d: %s", route.card, seed, why)
		}
		result[route.card] = out
	}
	return result
}

// playMigration plays a route on seed; the reason is empty when the Life showed it.
func playMigration(t *testing.T, c *content.Bundle, route migrationRoute, seed uint64) (map[string]any, string) {
	t.Helper()
	soul, err := engine.StartSoul(c, seed, route.birth)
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
					return nil, fmt.Sprintf("missing migration choice %q on %q", route.choice, route.card)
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
					return nil, "the voyage did not fail at a cost"
				}
			}
		}
	}
	life := soul.Life()
	residence := life.Residence()
	if len(outcome) == 0 || residence.Territory != route.destination || life.Origin().Territory != route.birth.Territory ||
		movedIn != 0 && len(history) == 0 {
		return nil, fmt.Sprintf("%s outcome %v, Residence %+v, history %v", route.card, outcome, residence, history)
	}
	replay, err := engine.ReplaySoul(c, seed, route.birth, log)
	if err != nil {
		t.Fatal(err)
	}
	if replay.Life().Residence() != residence {
		t.Fatal("migration replay changed the Residence")
	}
	return map[string]any{
		"seed": seed, "birth_year": route.birth.Year, "origin": route.birth.Territory, "actions": log,
		"outcome": outcome, "residence": residence, "history_after_move": history,
	}, ""
}
