//go:build balance

package main

import (
	"math"
	"os"
	"strings"
	"testing"

	"cestlavie/server/balance"
	"cestlavie/server/content"
)

func TestPhase6fPursuitBalance(t *testing.T) {
	c, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	const n = 4000
	for _, pair := range phase6fCohorts {
		if pair.bright == "" {
			continue
		}
		t.Run(pair.pursuit, func(t *testing.T) {
			run := func(pursuit string) balance.Report {
				t.Helper()
				r, err := balance.Simulate(c, balance.Config{Pursuit: pursuit, Cohort: pair.birth, Lives: n, Seed: 1})
				if err != nil {
					t.Fatal(err)
				}
				if r.Started < n/2 {
					t.Fatalf("%s: only %d of %d Lives entered the Pursuit", pursuit, r.Started, n)
				}
				var out strings.Builder
				Print(&out, r)
				t.Log("\n" + out.String())
				return r
			}

			bright, dark := run(pair.bright), run(pair.pursuit)
			b, d := bright.Axes[balance.Composite], dark.Axes[balance.Composite]
			if ratio := d.Median / b.Median; math.Abs(ratio-1) > 0.10 {
				t.Errorf("composite median %.2f vs %.2f (%.2fx), want within 10%%", d.Median, b.Median, ratio)
			}
			if ratio := d.Spread() / b.Spread(); ratio < 1.2 || ratio > 2.0 {
				t.Errorf("composite spread %.2f vs %.2f (%.2fx), want 1.2–2.0x", d.Spread(), b.Spread(), ratio)
			}
			if d.P90 <= b.P90 || d.Low10 >= b.Low10 {
				t.Errorf("dark P90 %.2f and worst-decile mean %.2f vs bright %.2f and %.2f, want higher ceiling and lower floor",
					d.P90, d.Low10, b.P90, b.Low10)
			}
			if dark.Axes["wealth"].Median <= bright.Axes["wealth"].Median &&
				dark.Axes["power"].Median <= bright.Axes["power"].Median {
				t.Error("dark path wins neither Wealth nor Power")
			}
			if dark.NeverCaught < 0.3 || dark.NeverCaught > 0.7 {
				t.Errorf("%.0f%% of dark Lives never caught, want 30–70%%", 100*dark.NeverCaught)
			}
			branches := 0
			for _, choice := range []string{"bribe", "flee", "inform", "trial"} {
				if dark.Continuations["arrest/"+choice] >= n/100 {
					branches++
				}
			}
			if branches < 3 {
				t.Errorf("arrest rarely led to three different continuations: %v", dark.Continuations)
			}

			// Separate runs match every birth, seed, and natural-journey assignment across the pair.
			t.Run("afterlife", func(t *testing.T) {
				cfg := balance.AfterlifeConfig{Souls: 2000, Seed: 2, Cohort: pair.birth}
				cfg.Pursuits, cfg.Dark = []string{pair.pursuit}, []string{pair.pursuit}
				dark, err := balance.AfterlifeSimulate(c, cfg)
				if err != nil {
					t.Fatal(err)
				}
				cfg.Pursuits, cfg.Dark, cfg.Bright = []string{pair.bright}, nil, []string{pair.bright}
				bright, err := balance.AfterlifeSimulate(c, cfg)
				if err != nil {
					t.Fatal(err)
				}
				for cosmology, result := range bright.Standings {
					if dark.Standings[cosmology] == nil {
						dark.Standings[cosmology] = &balance.Standing{}
					}
					standing := dark.Standings[cosmology]
					standing.Bright, standing.BrightN = result.Bright, result.BrightN
				}
				checkAfterlifeStandings(t, dark.Standings)
			})
		})
	}
}
