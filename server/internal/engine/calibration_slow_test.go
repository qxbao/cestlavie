//go:build slow

package engine_test

import (
	"math"
	"testing"

	"cestlavie/server/internal/engine"
)

// Bulk simulation: the Lives the engine produces must realise the mortality of the data tables.
//
// Mortality follows the calendar year, so a cohort born in 1850 lives through the improving
// mortality of later decades and cannot be compared with the table of 1850. The test therefore
// freezes the world at the sampled Territory–year (a stationary population) and compares the
// simulated under-5 mortality and life expectancy at birth with the published table values
// (u5 from UN WPP / era anchors, e0 as published), which are independent of the engine.
//
// Tolerances: sampling error (4 standard errors) plus a systematic allowance for the individual
// Birth Standing / income modifiers, which are normalised but not exactly mean-preserving
// (under-5: 0.015 absolute; life expectancy: 1.5 years).
func TestSimulatedMortalityMatchesTables(t *testing.T) {
	const n = 8000
	samples := []struct {
		territory string
		year      int
	}{
		{"uk", 1850}, {"india", 1850}, {"russia", 1850}, {"vietnam_south", 1850}, {"china", 1850},
		{"usa", 2000}, {"china", 2000}, {"vietnam_north", 2000}, {"russia", 2000}, {"india", 2000},
		{"uk", 2075},
	}
	for _, s := range samples {
		t.Run(s.territory, func(t *testing.T) {
			c := loadSample(t)
			c.Life.EventChance = 0 // no random event cards
			c.Life.Debt = nil      // no scheduled loan decisions
			c.Occupations = nil    // no job boards
			w := c.World
			tr := w.Territory(s.territory)
			frozen := *tr.At(s.year)
			for y := w.From; y <= w.To; y++ {
				*tr.At(y) = frozen
			}

			var under5 int
			var sumAge, sumSq float64
			for seed := uint64(1); seed <= n; seed++ {
				// Born at the start of the frozen timeline: the world is stationary, so the birth year does
				// not change mortality, and every Life dies long before the End of the Three Worlds.
				l, err := engine.Start(c, seed, engine.Birth{Year: w.From, Territory: s.territory})
				if err != nil {
					t.Fatal(err)
				}
				years := l.Advance()
				last := years[len(years)-1]
				if !last.Died {
					t.Fatalf("Life %d did not run to death", seed)
				}
				if last.Age <= 4 {
					under5++
				}
				age := float64(last.Age) + 0.5
				sumAge += age
				sumSq += age * age
			}

			gotU5 := float64(under5) / n
			wantU5 := frozen.Mortality.U5
			tolU5 := 4*math.Sqrt(wantU5*(1-wantU5)/n) + 0.015
			if math.Abs(gotU5-wantU5) > tolU5 {
				t.Errorf("%s %d: under-5 mortality %.4f, table %.4f (±%.4f)", s.territory, s.year, gotU5, wantU5, tolU5)
			}

			gotE0 := sumAge / n
			sd := math.Sqrt(sumSq/n - gotE0*gotE0)
			tolE0 := 4*sd/math.Sqrt(n) + 1.5
			if math.Abs(gotE0-frozen.E0) > tolE0 {
				t.Errorf("%s %d: life expectancy at birth %.2f, table %.2f (±%.2f)", s.territory, s.year, gotE0, frozen.E0, tolE0)
			}
			t.Logf("%s %d: u5 %.4f (table %.4f), e0 %.2f (table %.2f)", s.territory, s.year, gotU5, wantU5, gotE0, frozen.E0)
		})
	}
}
