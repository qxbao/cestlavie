//go:build slow

package engine_test

import (
	"math"
	"testing"

	"cestlavie/server/content"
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
			t.Parallel()
			// The fixture catalogue (ADR 0014) draws no shipped card or Moment, so new content never moves the sample.
			c := loadFixture(t)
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
				// An illness arc stops on its diagnosis card; the driver takes the first choice and plays on.
				last := terminalCauseYear(t, causeBulkLife(t, c, s.territory, seed))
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

func frozenCauseWorld(t *testing.T, territory string, year int) *content.Bundle {
	t.Helper()
	c := loadFixture(t) // no shipped card or Moment (ADR 0014)
	c.Life.EventChance = 0
	c.Life.Debt = nil
	c.Occupations = nil
	tr := c.World.Territory(territory)
	frozen := *tr.At(year)
	for y := c.World.From; y <= c.World.To; y++ {
		*tr.At(y) = frozen
	}
	return c
}

func causeBulkLife(t *testing.T, c *content.Bundle, territory string, seed uint64) *engine.Life {
	t.Helper()
	life, err := engine.Start(c, seed, engine.Birth{Year: c.World.From, Territory: territory})
	if err != nil {
		t.Fatal(err)
	}
	return life
}

func terminalCauseYear(t *testing.T, life *engine.Life) engine.Year {
	t.Helper()
	for {
		years := life.Advance()
		if len(years) == 0 {
			t.Fatal("Life ended without a death")
		}
		last := years[len(years)-1]
		if last.Died {
			if last.DeathCause == "" {
				t.Fatal("mortal death has no cause")
			}
			return last
		}
		if last.Decision != nil {
			if _, err := life.Choose(last.Decision.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestSimulatedCauseMix(t *testing.T) {
	const n = 2400
	for _, sample := range []struct {
		territory string
		year      int
		want      map[string]float64
	}{
		{"india", 1850, map[string]float64{"cholera": .09, "tuberculosis": .13, "infection": .38, "cardiovascular": .06}},
		{"uk", 1900, map[string]float64{"cholera": .005, "tuberculosis": .10, "infection": .25, "cardiovascular": .23}},
		{"usa", 2000, map[string]float64{"lung_cancer": .05, "cancer": .17, "road_accident": .014, "cardiovascular": .32}},
	} {
		t.Run(sample.territory, func(t *testing.T) {
			t.Parallel()
			c := frozenCauseWorld(t, sample.territory, sample.year)
			// An illness arc may end in a narrower cause than the data's (a stroke is a cardiovascular death in the
			// tables); count it under the cause it was drawn as.
			drawnAs := map[string]string{}
			for _, d := range c.Life.Illness.Diseases {
				if d.Cause != d.From {
					drawnAs[d.Cause] = d.From
				}
			}
			counts := make(map[string]int)
			for seed := uint64(1); seed <= n; seed++ {
				cause := terminalCauseYear(t, causeBulkLife(t, c, sample.territory, seed)).DeathCause
				if from, ok := drawnAs[cause]; ok {
					cause = from
				}
				counts[cause]++
			}
			for cause, want := range sample.want {
				got := float64(counts[cause]) / n
				tol := 4 * math.Sqrt(want*(1-want)/n)
				if math.Abs(got-want) > tol {
					t.Errorf("%d %s: observed %.3f, data %.3f (tolerance %.3f)", sample.year, cause, got, want, tol)
				}
			}
		})
	}
	t.Run("tobacco", func(t *testing.T) {
		c := frozenCauseWorld(t, "usa", 2000)
		// Keep the same mortality inputs on both sides of the paired experiment.
		for i := range c.Investment.Habits {
			c.Investment.Habits[i].HealthCost = 0
			c.Investment.Habits[i].Cost = 0
		}
		for i := range c.Investment.Spends {
			if c.Investment.Spends[i].ID == "start_tobacco" {
				c.Investment.Spends[i].Price = 0
			}
		}
		var paired, smokers, controls int
		for seed := uint64(1); seed <= n; seed++ {
			exposed := causeBulkLife(t, c, "usa", seed)
			if _, err := exposed.Choose("invest:1868:spend:start_tobacco"); err != nil {
				continue // the Life did not reach the exposure year
			}
			paired++
			if terminalCauseYear(t, exposed).DeathCause == "lung_cancer" {
				smokers++
			}
			control := causeBulkLife(t, c, "usa", seed)
			if terminalCauseYear(t, control).DeathCause == "lung_cancer" {
				controls++
			}
		}
		t.Logf("lung cancer: %d smokers, %d controls, %d paired Lives", smokers, controls, paired)
		if paired < n/2 || smokers < controls+paired/25 {
			t.Errorf("lung cancer must increase by at least 4 points: smokers %d, controls %d, paired %d", smokers, controls, paired)
		}
	})
	t.Run("mining", func(t *testing.T) {
		c := frozenCauseWorld(t, "uk", 1900)
		var paired, miners, controls int
		for seed := uint64(1); seed <= n; seed++ {
			exposed := causeBulkLife(t, c, "uk", seed)
			if _, err := exposed.ApplyWorkAction("work:1868:apply:miner"); err != nil || exposed.Occupation().ID != "miner" {
				continue
			}
			death := terminalCauseYear(t, exposed)
			if death.Work.Occupation != "miner" {
				continue
			}
			paired++
			if death.DeathCause == "other_accident" {
				miners++
			}
			control := causeBulkLife(t, c, "uk", seed)
			if terminalCauseYear(t, control).DeathCause == "other_accident" {
				controls++
			}
		}
		t.Logf("accident deaths: %d miners, %d controls, %d paired Lives", miners, controls, paired)
		if paired < 100 || miners < controls+paired/25 {
			t.Errorf("mining must increase accident deaths by at least 4 points: miners %d, controls %d, paired %d", miners, controls, paired)
		}
	})
}
