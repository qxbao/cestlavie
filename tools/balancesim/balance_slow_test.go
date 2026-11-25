//go:build slow

package main

import (
	"math"
	"os"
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
// Targets: the dark composite median within ±10% of the bright one, the dark spread (standard
// deviation of the composite) at least 1.2× the bright one. The run must stay under a minute.
// Dark Lives must also offer several continuations of an arrest and a good share must never be
// caught; the decision cards must come one per 2–3 years on every path, with some in childhood.
func TestProofPathsAreBalanced(t *testing.T) {
	const n = 10000
	start := time.Now()
	c, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	reports := map[string]balance.Report{}
	for _, p := range Paths {
		r, err := balance.Simulate(c, balance.Config{Pursuit: p, Lives: n, Seed: 1})
		if err != nil {
			t.Fatal(err)
		}
		reports[p] = r
		var sb strings.Builder
		Print(&sb, r)
		t.Log("\n" + sb.String())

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
		if ratio := dark.Spread() / bright.Spread(); ratio < 1.2 {
			t.Errorf("%s vs %s: dark spread %.1f is %.2f× the bright %.1f, want at least 1.2×",
				pair[1], pair[0], dark.Spread(), ratio, bright.Spread())
		}
	}

	for _, p := range []string{"gang", "corrupt", "con"} {
		r := reports[p]
		if r.NeverCaught < 0.2 || r.NeverCaught > 0.9 {
			t.Errorf("%s: %.0f%% of the Lives were never caught, want a non-trivial share but not all", p, 100*r.NeverCaught)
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

	if d := time.Since(start); d > time.Minute {
		t.Errorf("the balance run took %v, want under 60s", d)
	}
}
