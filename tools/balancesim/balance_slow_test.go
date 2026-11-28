//go:build slow

package main

import (
	"maps"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"cestlavie/server/balance"
	"cestlavie/server/content"
)

// Bulk simulation of the six proof paths (design: Life): each dark path must reach a Legacy
// comparable to its bright counterpart, with a higher variance. The pairs share a trade of the
// world: the office (civil service / corrupt official), the market (trade / con artist) and
// force (military / organized crime).
//
// Targets (design: Life, balance rules): the dark composite median within ±10% of the bright one;
// the dark spread (standard deviation of the composite) 1.2–2.0× the bright one; the dark P90 above
// the bright one and the mean of the dark path's worst 10% below the bright path's; the dark path wins on wealth or power. The run must stay under a minute.
// Dark Lives must also offer several continuations of an arrest and a good share must never be
// caught; the decision cards must come one per 2–3 years on every path, with some in childhood.
func TestProofPathsAreBalanced(t *testing.T) {
	const n = 1500 // fits 60 s on 4 cores (GOMAXPROCS=4: 40 s); 2000 takes 63 s
	const minLow10Gap = 1.0 // composite Legacy points
	start := time.Now()
	c, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	reports := map[string]balance.Report{}
	for _, p := range Paths {
		r, err := balance.Simulate(c, balance.Config{Pursuit: p, Lives: n, Seed: 1, WithInvestments: true})
		if err != nil {
			t.Fatal(err)
		}
		reports[p] = r
		var sb strings.Builder
		Print(&sb, r)
		t.Log("\n" + sb.String())
		t.Logf("%s: investment actions %+v", p, r.Investments)
		spends, businesses := r.Investments.BrightSpends, r.Investments.BrightBusinesses
		if p == "corrupt" || p == "con" || p == "gang" {
			spends, businesses = r.Investments.DarkSpends, r.Investments.DarkBusinesses
		}
		if spends < n/100 || businesses < n/100 || r.Investments.Assets < n/100 || r.Investments.Habits < n/100 {
			t.Errorf("%s: too few Lives took a spend and opened a Business to exercise both systems", p)
		}

		if r.Started < n/2 {
			t.Errorf("%s: only %d of %d Lives walked the path", p, r.Started, n)
		}
		if r.YearsPerCard < 2 || r.YearsPerCard > 3 {
			t.Errorf("%s: one decision card per %.2f years, want 2–3", p, r.YearsPerCard)
		}
		if r.ChildhoodCards < 1 {
			t.Errorf("%s: %.2f cards per Life at ages 5–13, want some", p, r.ChildhoodCards)
		}
	}

	for _, pair := range [][2]string{{"civil", "corrupt"}, {"trade", "con"}, {"military", "gang"}} {
		bright, dark := reports[pair[0]].Axes[balance.Composite], reports[pair[1]].Axes[balance.Composite]
		if ratio := dark.Median / bright.Median; math.Abs(ratio-1) > 0.10 {
			t.Errorf("%s vs %s: dark median %.1f is %.0f%% of the bright %.1f, want within ±10%%",
				pair[1], pair[0], dark.Median, 100*ratio, bright.Median)
		}
		if ratio := dark.Spread() / bright.Spread(); ratio < 1.2 || ratio > 2.0 {
			t.Errorf("%s vs %s: dark spread %.1f is %.2f× the bright %.1f, want 1.2–2.0×",
				pair[1], pair[0], dark.Spread(), ratio, bright.Spread())
		}
		// Tails: a dark path reaches higher and falls harder.
		if dark.P90 <= bright.P90 {
			t.Errorf("%s vs %s: dark P90 %.1f is not above the bright P90 %.1f", pair[1], pair[0], dark.P90, bright.P90)
		}
		low10Gap := bright.Low10 - dark.Low10
		t.Logf("%s vs %s: median %.3fx, spread %.3fx, worst-decile mean %.2f vs %.2f (gap %.2f)",
			pair[1], pair[0], dark.Median/bright.Median, dark.Spread()/bright.Spread(), dark.Low10, bright.Low10, low10Gap)
		if low10Gap < minLow10Gap {
			t.Errorf("%s vs %s: dark worst 10%% average %.2f vs bright %.2f, want at least %.1f points lower",
				pair[1], pair[0], dark.Low10, bright.Low10, minLow10Gap)
		}
		// Axis profile: the dark path wins on wealth or power (it may lose on longevity, lineage,
		// happiness).
		bw, dw := reports[pair[0]].Axes["wealth"].Median, reports[pair[1]].Axes["wealth"].Median
		bp, dp := reports[pair[0]].Axes["power"].Median, reports[pair[1]].Axes["power"].Median
		if dw <= bw && dp <= bp {
			t.Errorf("%s vs %s: dark wins neither wealth (%.0f vs %.0f) nor power (%.0f vs %.0f)",
				pair[1], pair[0], dw, bw, dp, bp)
		}
	}

	for _, p := range []string{"gang", "corrupt", "con"} {
		r := reports[p]
		// Design (Life, balance rules, after phase 4b): 30–70% of dark Lives are never caught.
		if r.NeverCaught < 0.3 || r.NeverCaught > 0.7 {
			t.Errorf("%s: %.0f%% of the Lives were never caught, want 30–70%%", p, 100*r.NeverCaught)
		}
		branches := 0
		for _, k := range []string{"arrest/bribe", "arrest/flee", "arrest/inform", "arrest/trial"} {
			if r.Continuations[k] >= 100 {
				branches++
			}
		}
		if branches < 3 {
			t.Errorf("%s: arrest led to %d different continuations (%v), want at least 3", p, branches, r.Continuations)
		}
	}

	// Wall time, measured while the slow gate runs packages in parallel: warn above the 60 s target,
	// fail only above twice that (same rule as make check).
	d := time.Since(start)
	t.Logf("%d seeded Lives, including %d on the six proof paths, completed in %v", n*len(Paths), n*6, d)
	switch {
	case d > 2*time.Minute:
		t.Errorf("the balance run took %v, want under 60s", d)
	case d > time.Minute:
		t.Logf("WARNING: the balance run took %v (target 60s); the machine may be busy", d)
	}
}

// Every Pursuit (and the extra eligible cohorts that once ran denser) keeps one decision card per 2–3 years
// and a 70-year Life within 15–22 minutes at 1×; the zero-lineage samples are explained (docs/game-design.md).
func TestPursuitPacing(t *testing.T) {
	c, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	cohorts := map[string]balance.BirthCohort{}
	for _, p := range phase6fCohorts {
		cohorts[p.pursuit] = p.birth
	}
	check := func(t *testing.T, cfg balance.Config) {
		r, err := balance.Simulate(c, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if r.Started == 0 {
			t.Fatal("no sampled Lives took the Pursuit")
		}
		if r.YearsPerRandomCard < 2 || r.YearsPerRandomCard > 3 {
			t.Errorf("one random decision card per %.3f years, want 2-3", r.YearsPerRandomCard)
		}
		if r.MedianLifeYears <= 0 || r.MedianDecisionCards <= 0 {
			t.Fatalf("invalid median Life: %.1f years, %.1f cards", r.MedianLifeYears, r.MedianDecisionCards)
		}
		cardsAt70 := 70 * r.MedianDecisionCards / r.MedianLifeYears
		minutes := estimatedPlayMinutes(70, cardsAt70)
		t.Logf("%.3f years per random decision card (%d entered), 70-year Life in %.2f min at 1x", r.YearsPerRandomCard, r.Started, minutes)
		if minutes < 15 || minutes > 22 {
			t.Errorf("70-year Life at 1x takes %.2f min, want 15-22", minutes)
		}
		lineage := r.Axes["lineage"]
		mark := r.Axes["historical_mark"]
		switch cfg.Pursuit {
		case "daily", "study", "faith", "revolutionary":
			t.Logf("Lineage P90 %.1f, Historical Mark P90 %.1f", lineage.P90, mark.P90)
			if lineage.P90 <= 0 {
				t.Errorf("no Lineage at P90 on %s, want Lives with children", cfg.Pursuit)
			}
		case "monk":
			t.Logf("Lineage P90 %.1f", lineage.P90)
			if lineage.P90 != 0 {
				t.Errorf("Lineage at P90 is %.1f for the celibate monk run, want zero", lineage.P90)
			}
		}
		if cfg.Pursuit == "revolutionary" && mark.P90 <= 0 {
			t.Error("no Historical Mark at P90 on revolutionary, want some publicly remembered Lives")
		}
	}
	for _, p := range c.Pursuits {
		t.Run(p.ID, func(t *testing.T) {
			check(t, balance.Config{Pursuit: p.ID, Cohort: cohorts[p.ID], Lives: 1000, Seed: 1})
		})
	}
	t.Run("additional_cohorts", func(t *testing.T) {
		for _, cfg := range []balance.Config{
			{Pursuit: "monk", Cohort: balance.BirthCohort{Territory: "vietnam_south", From: 1900, To: 1920}, Lives: 10000, Seed: 1},
			{Pursuit: "revolutionary", Cohort: balance.BirthCohort{Territory: "china", From: 1900, To: 1920}, Lives: 10000, Seed: 1},
			{Pursuit: "healer", Cohort: balance.BirthCohort{Territory: "vietnam_north", From: 1920, To: 1930}, Lives: 10000, Seed: 1},
		} {
			t.Run(cfg.Pursuit+"_"+cfg.Cohort.Territory, func(t *testing.T) { check(t, cfg) })
		}
	})
}

func TestVarietyBelowTarget(t *testing.T) {
	c, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	buckets, err := balance.MeasureVariety(c, defaultVarietySize, 1)
	if err != nil {
		t.Fatal(err)
	}
	if want := len(c.World.Territories) * len(balance.VarietyPeriods); len(buckets) != want {
		t.Fatalf("measured %d variety buckets, want %d", len(buckets), want)
	}
	for _, b := range buckets {
		if b.Shared >= 0.30 {
			t.Errorf("%s %d-%d: %.4f%% overlap, want below 30%%", b.Territory, b.From, b.To, 100*b.Shared)
		}
	}
}

// Bulk simulation of whole cycles (phase 4b): every Realm of the Underworld – Six Paths can be reached
// (Judgment sends Souls there, or a Soul seeking it gets there), every Role ladder can be climbed to its top,
// and an Afterlife journey is comparable to a Life in length and in decision cards.
func TestAfterlifeIsReachableAndComparableToALife(t *testing.T) {
	c, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := balance.AfterlifeSimulate(c, balance.AfterlifeConfig{Souls: 6000, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	var sb strings.Builder
	PrintAfterlife(&sb, r)
	t.Log("\n" + sb.String())

	for _, realm := range c.Afterlife.Realms {
		if tg := r.Targets[realm.ID]; r.Judged[realm.ID] == 0 && tg.Reached == 0 {
			t.Errorf("Realm %s is never reached: Judgment does not send Souls there and %d seeking Souls failed", realm.ID, tg.Tried)
		}
	}
	for _, role := range c.Afterlife.Roles {
		if l := r.Ladders[role.ID]; l.Entered == 0 || l.Top == 0 {
			t.Errorf("the ladder of %s is not climbed to the top: %d Souls entered, %d reached it", role.ID, l.Entered, l.Top)
		}
	}
	if r.Journeys < 500 {
		t.Fatalf("only %d natural Afterlife journeys were measured", r.Journeys)
	}
	if ratio := r.AfterYears / r.LifeYears; ratio < 0.65 || ratio > 1.35 {
		t.Errorf("an Afterlife lasts %.0f years against %.0f of a Life (%.2f×), want within 0.65–1.35×", r.AfterYears, r.LifeYears, ratio)
	}
	if ratio := r.AfterCards / r.LifeCards; ratio < 0.65 || ratio > 1.35 {
		t.Errorf("an Afterlife holds %.0f decision cards against %.0f of a Life (%.2f×), want within 0.65–1.35×", r.AfterCards, r.LifeCards, ratio)
	}
}

// After-death balance (design: Life, balance rules, after phase 4b): no Cosmology punishes dark Lives
// systematically, and at least one treats them equal or better. Souls of the proof paths take the natural
// Afterlife journey. Role holders are compared by how much of their ladder they climb; the
// Cosmologies are the ones that judged them. The Pursuits are the seven of Paths (an odd number, so that the
// natural journeys, every other Soul, still cover all of them).
func TestAfterDeathDoesNotPunishDarkLives(t *testing.T) {
	c, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := balance.AfterlifeSimulate(c, balance.AfterlifeConfig{
		Souls: 20000, Seed: 2, Pursuits: Paths,
		Dark: []string{"gang", "corrupt", "con"}, Bright: []string{"civil", "trade", "military"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var sb strings.Builder
	PrintAfterlife(&sb, r)
	t.Log("\n" + sb.String())

	// A Cosmology that random Souls rarely reach (Norse: only a Conversion to Ásatrú gets a Life there, about
	// a dozen Souls in 20000) is measured on its own cohort of Souls born where the Conversion card exists,
	// who always answer it with "join". The floor stays the same.
	if s := r.Standings["norse"]; s == nil || s.DarkN < minRoleHolders || s.BrightN < minRoleHolders {
		cohort, err := balance.AfterlifeSimulate(c, balance.AfterlifeConfig{
			Souls: 8000, Seed: 3, Pursuits: Paths,
			Cohort: balance.BirthCohort{Territory: "uk", From: 1900, To: 1960},
			Dark:   []string{"gang", "corrupt", "con"}, Bright: []string{"civil", "trade", "military"},
			Prefer: map[string]string{"conversion_asatru": "join"},
		})
		if err != nil {
			t.Fatal(err)
		}
		r.Standings["norse"] = cohort.Standings["norse"]
		t.Logf("norse: measured on a cohort of %d Souls born in the UK in 1900-1960 who join the Ásatrú Conversion", cohort.Souls)
	}

	hasParity := false
	for _, cosmology := range []string{"underworld", "christianity", "islam", "norse"} {
		standing := r.Standings[cosmology]
		if standing == nil {
			t.Errorf("%s: no Role holders measured, want at least %d per group", cosmology, minRoleHolders)
			continue
		}
		if standing.DarkN < minRoleHolders || standing.BrightN < minRoleHolders {
			t.Errorf("%s: %d dark and %d bright Role holders, want at least %d per group",
				cosmology, standing.DarkN, standing.BrightN, minRoleHolders)
			continue
		}
		ratio := standing.Ratio()
		t.Logf("%s Role holders: dark %.3f (%d), bright %.3f (%d), ratio %.3fx",
			cosmology, standing.Dark, standing.DarkN, standing.Bright, standing.BrightN, ratio)
		if ratio < minStandingRatio {
			t.Errorf("%s: dark Role holders climb %.3fx as far as bright Role holders, want at least %.2fx",
				cosmology, ratio, minStandingRatio)
		}
		hasParity = hasParity || ratio >= equalStandingRatio
	}
	if !hasParity {
		t.Errorf("no Cosmology treats dark Role holders equal or better (ratio of at least %.2f)", equalStandingRatio)
	}
}

const (
	minRoleHolders     = 40
	minStandingRatio   = 0.50
	equalStandingRatio = 0.95
)

func checkAfterlifeStandings(t *testing.T, standings map[string]*balance.Standing) {
	t.Helper()
	judged, fair := 0, 0
	for _, k := range slices.Sorted(maps.Keys(standings)) {
		s := standings[k]
		if s.DarkN < minRoleHolders || s.BrightN < minRoleHolders {
			t.Logf("%s: %d dark and %d bright Role holders, too few to judge", k, s.DarkN, s.BrightN)
			continue
		}
		t.Logf("%s: %d dark and %d bright Role holders, ladder shares %.3f and %.3f (%.3fx)",
			k, s.DarkN, s.BrightN, s.Dark, s.Bright, s.Ratio())
		judged++
		switch ratio := s.Ratio(); {
		case ratio < minStandingRatio:
			t.Errorf("%s punishes dark Lives: they climb %.2f of the ladder against %.2f for bright ones (%.2f×, want at least %.2f×)",
				k, s.Dark, s.Bright, ratio, minStandingRatio)
		case ratio >= equalStandingRatio:
			fair++
		}
	}
	if judged < 2 {
		t.Fatalf("only %d Cosmologies had enough dark and bright Role holders to be compared", judged)
	}
	if fair == 0 {
		t.Errorf("no Cosmology treats dark Lives equal or better (ratio of at least %.2f)", equalStandingRatio)
	}
}
