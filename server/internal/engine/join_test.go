package engine_test

import (
	"testing"

	"cestlavie/server/internal/engine"
)

// A `join` hook puts the Life into the named Occupation at the named rank, as an accepted job offer would.
func TestJoinHookTakesTheOccupationAtTheRank(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	for seed := uint64(1); seed <= 20; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{Year: 2030, Territory: "usa"})
		if err != nil {
			t.Fatal(err)
		}
		joined := false
		for l.Status() != engine.Dead && l.Age() <= 21 && !joined {
			ys := l.Advance()
			for _, y := range ys {
				for _, e := range y.Entries {
					joined = joined || e.EventID == "fx_passage_join"
				}
			}
			if p := l.Pending(); p != nil {
				if _, err := l.Choose(p.Choices[0].ID); err != nil {
					t.Fatal(err)
				}
			} else if len(ys) == 0 {
				break
			}
		}
		if !joined {
			continue
		}
		if w := l.Work(); w.Occupation != "army_service" || w.Rank != "established" {
			t.Fatalf("seed %d: after join the Life works as %q at %q, want army_service at established", seed, w.Occupation, w.Rank)
		}
		return
	}
	t.Fatal("no Life met the join card")
}
