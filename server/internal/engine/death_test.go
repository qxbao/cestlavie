package engine_test

import (
	"slices"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

func TestNewbornDeathCause(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	const year = 2000
	conditions := c.World.Territory("usa").At(year)
	conditions.Mortality = content.NewMortality(1, 0, 0)
	conditions.CauseMix = make([]float64, len(content.DeathCauseIDs))
	conditions.CauseMix[slices.Index(content.DeathCauseIDs[:], "lung_cancer")] = 1
	life, err := engine.Start(c, 7, engine.Birth{Year: year, Territory: "usa"})
	if err != nil {
		t.Fatal(err)
	}
	years := life.Advance()
	if len(years) != 1 || !years[0].Died || years[0].DeathCause != "perinatal" {
		t.Fatalf("expected a neonatal cause for the newborn death, got %+v", years)
	}
}

func TestMaternalDeathAtChildbirth(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	c.Life.EventChance, c.Life.Figures.ChildChance, c.Life.Figures.Unplanned = 1, 1, nil
	c.Life.Debt, c.Occupations = nil, nil
	c.Events = []*content.Event{{
		ID: "marriage_fixture", Weight: 1, Once: true,
		Outcomes: []content.Outcome{{Weight: 1, Figures: []content.FigureAdd{{Role: content.RoleSpouse}}}},
	}}
	const born = 1900
	territory := c.World.Territory("uk")
	for year := born; year <= born+18; year++ {
		at := territory.At(year)
		at.Mortality = content.NewMortality(0, 0, 0)
		at.MaternalMortality = 1
	}
	for _, maleShare := range []float64{0, 1} {
		territory.At(born).MaleBirthShare = maleShare
		soul, err := engine.StartSoul(c, 7, engine.Birth{Year: born, Territory: "uk"})
		if err != nil {
			t.Fatal(err)
		}
		years := soul.Advance()
		for _, year := range years {
			if !slices.ContainsFunc(year.Entries, func(entry engine.Entry) bool { return entry.EventID == "figure_child" }) {
				if year.Died {
					t.Fatal("the Life died before childbirth")
				}
				continue
			}
			if maleShare == 0 && (!year.Died || year.DeathCause != "maternal" || soul.Stage() != engine.StageJudgment) {
				t.Fatalf("expected maternal death and Judgment in the childbirth year, got %q at age %d", year.DeathCause, year.Age)
			}
			if maleShare == 1 && year.Died {
				t.Fatal("the father died of childbirth")
			}
			break
		}
		if !slices.ContainsFunc(years, func(year engine.Year) bool {
			return slices.ContainsFunc(year.Entries, func(entry engine.Entry) bool { return entry.EventID == "figure_child" })
		}) {
			t.Fatal("fixture did not reach childbirth")
		}
	}
}

func TestWorldLineWarCausesDeaths(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	war := *c.Scenario("regional_war")
	war.Probability = 1
	c.Scenarios = []*content.Scenario{&war}
	for _, tc := range []struct {
		territory string
		year      int
		wantWar   bool
	}{
		{"china", 2032, true},
		{"china", 2027, false},
		{"usa", 2032, false},
	} {
		c.World.Territory(tc.territory).At(tc.year).Mortality = content.NewMortality(1, 0, 0)
		seenWar := false
		for seed := uint64(1); seed <= 64; seed++ {
			soul, err := engine.StartSoul(c, seed, engine.Birth{Year: tc.year, Territory: tc.territory})
			if err != nil {
				t.Fatal(err)
			}
			years := soul.Advance()
			if len(years) != 1 || !years[0].Died {
				t.Fatal("fixture did not produce a death in the chosen year")
			}
			switch years[0].DeathCause {
			case "battle":
				t.Fatal("a newborn cannot be a combatant")
			case "war":
				seenWar = true
			}
		}
		if seenWar != tc.wantWar {
			t.Errorf("%s %d war deaths: got %t, want %t", tc.territory, tc.year, seenWar, tc.wantWar)
		}
	}
}
