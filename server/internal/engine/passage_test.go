package engine_test

import (
	"testing"

	"cestlavie/server/internal/engine"
)

// A passage card comes in the first year its window opens, without the event-chance roll, in every Life it touches;
// a failure that plans the card itself brings the `once` card back a year later (a retake) until its `still` ends.
func TestPassageComesOnTimeAndRetakesUntilStillEnds(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	for seed := uint64(1); seed <= 12; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{Year: 2028, Territory: "france"})
		if err != nil {
			t.Fatal(err)
		}
		var ages []int
		for l.Status() != engine.Dead && l.Age() <= 20 {
			if p := l.Pending(); p != nil {
				choice := p.Choices[0].ID
				if p.EventID == "fx_passage_exam" {
					ages = append(ages, l.Age())
					choice = "sit"
				}
				if _, err := l.Choose(choice); err != nil {
					t.Fatal(err)
				}
				continue
			}
			if len(l.Advance()) == 0 && l.Pending() == nil {
				break
			}
		}
		if l.Status() == engine.Dead && l.Age() < 15 {
			continue
		}
		// First eligible year at 12 (2040), retakes at 13 and 14, none at 15 (still: age <= 14).
		if len(ages) != 3 || ages[0] != 12 || ages[1] != 13 || ages[2] != 14 {
			t.Errorf("seed %d: exam at ages %v, want [12 13 14]", seed, ages)
		}
	}
}

// A plan-only card (`when: "false"`, not `once`) that plans itself comes back each year until its `still` ends: a
// retry does not need a `when` that only a plan can satisfy.
func TestPlanOnlyCardThatPlansItselfReturns(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	for seed := uint64(1); seed <= 6; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{Year: 2028, Territory: "france"})
		if err != nil {
			t.Fatal(err)
		}
		var ages []int
		for l.Status() != engine.Dead && l.Age() <= 20 {
			if p := l.Pending(); p != nil {
				choice := p.Choices[0].ID
				switch p.EventID {
				case "fx_passage_exam":
					choice = "queue"
				case "fx_passage_queue":
					ages = append(ages, l.Age())
				}
				if _, err := l.Choose(choice); err != nil {
					t.Fatal(err)
				}
				continue
			}
			if len(l.Advance()) == 0 && l.Pending() == nil {
				break
			}
		}
		if l.Status() == engine.Dead && l.Age() < 17 {
			continue
		}
		// Queued at 12 (2040): the answer comes at 13, then each year to 16 (still: age <= 16).
		if len(ages) != 4 || ages[0] != 13 || ages[3] != 16 {
			t.Errorf("seed %d: queue at ages %v, want [13 14 15 16]", seed, ages)
		}
	}
}
