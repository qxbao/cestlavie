//go:build balance

// Loại đầu vào: civil/corrupt, trade/con, military/gang

package main_test

import (
	"os"
	"testing"

	"cestlavie/server/balance"
	"cestlavie/server/content"
)

func TestPhase9ProofPathTails(t *testing.T) {
	const (
		lives      = 10_000
		tailMargin = 1.0
		minSpread  = 1.22 // Leave 0.02x of headroom above the 1.20x floor.
		maxSpread  = 2.0
		minMedian  = 0.90
		maxMedian  = 1.10
	)
	c, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	composite := func(t *testing.T, pursuit string) balance.Dist {
		t.Helper()
		report, err := balance.Simulate(c, balance.Config{
			Pursuit: pursuit, Lives: lives, Seed: 1, WithInvestments: true,
		})
		if err != nil {
			t.Fatalf("%s: %v", pursuit, err)
		}
		dist, ok := report.Axes[balance.Composite]
		if !ok || report.Started == 0 {
			t.Fatalf("%s: no composite distribution for Lives on this path", pursuit)
		}
		return dist
	}
	for _, pair := range []struct{ bright, dark string }{
		{"civil", "corrupt"},
		{"trade", "con"},
		{"military", "gang"},
	} {
		t.Run(pair.bright+"/"+pair.dark, func(t *testing.T) {
			bright, dark := composite(t, pair.bright), composite(t, pair.dark)
			if gap := bright.Low10 - dark.Low10; !(gap >= tailMargin) {
				t.Errorf("worst-decile mean: dark %.3f, bright %.3f, want dark at least %.1f point lower",
					dark.Low10, bright.Low10, tailMargin)
			}
			if ratio := dark.Median / bright.Median; !(ratio >= minMedian && ratio <= maxMedian) {
				t.Errorf("dark/bright median ratio %.3f, want %.2f–%.2f", ratio, minMedian, maxMedian)
			}
			if ratio := dark.Spread() / bright.Spread(); !(ratio >= minSpread && ratio <= maxSpread) {
				t.Errorf("dark/bright spread ratio %.3f, want %.2f–%.2f", ratio, minSpread, maxSpread)
			}
		})
	}
}
