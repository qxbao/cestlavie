package engine_test

import (
	"testing"

	"cestlavie/server/internal/engine"
)

// A `join` hook puts the Life into the named Occupation at the named rank, as an accepted job offer would, and the
// scene then dresses the Life in that Occupation's outfit.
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
		// The next year's scene dresses the Life for that work (the fixture's army_service wears `soldier`).
		for l.Status() != engine.Dead {
			if p := l.Pending(); p != nil {
				if _, err := l.Choose(p.Choices[0].ID); err != nil {
					t.Fatal(err)
				}
				continue
			}
			ys := l.Advance()
			if len(ys) == 0 {
				continue
			}
			if p := ys[len(ys)-1].Picture; p == nil || p.Outfit != "soldier" {
				t.Fatalf("seed %d: a soldier's year must picture the soldier outfit, got %+v", seed, p)
			}
			break
		}
		return
	}
	t.Fatal("no Life met the join card")
}
