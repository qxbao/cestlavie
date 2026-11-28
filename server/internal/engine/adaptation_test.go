package engine_test

import (
	"testing"

	"cestlavie/server/internal/engine"
)

// A big Happiness level with no event behind it fades toward the baseline within two years, while the same Life
// without adaptation keeps it; the drift writes no ledger line.
func TestHappinessFadesTowardItsBaseline(t *testing.T) {
	t.Parallel()
	run := func(adapt bool) (happiness []int, lines int) {
		c := shippedBundle(t)
		c.Life.EventChance, c.Life.Moments, c.Life.SystemLines = 0, nil, nil
		c.Life.StartStats["happiness"] = 95
		if !adapt {
			c.Life.Adaptation = nil
		}
		life, err := engine.Start(c, 7, engine.Birth{Year: 1990, Territory: "usa"})
		if err != nil {
			t.Fatal(err)
		}
		for life.Status() != engine.Dead && life.Age() < 4 {
			for _, y := range life.Advance() {
				happiness = append(happiness, y.Stats.Happiness)
				lines += len(y.Entries)
			}
		}
		if life.Status() == engine.Dead {
			t.Fatal("the Life died before the fade could be observed")
		}
		return happiness, lines
	}
	faded, fadedLines := run(true)
	held, heldLines := run(false)
	if len(faded) < 4 || len(held) != len(faded) {
		t.Fatalf("unexpected years: %v / %v", faded, held)
	}
	if held[3] < 90 {
		t.Fatalf("without adaptation Happiness should stay near 95, got %v", held)
	}
	if faded[1] > faded[0]-15 || faded[3] > 65 {
		t.Fatalf("a gain should be mostly gone within two years: %v", faded)
	}
	if fadedLines != heldLines {
		t.Fatalf("the drift must add no ledger line: %d vs %d", fadedLines, heldLines)
	}
}
