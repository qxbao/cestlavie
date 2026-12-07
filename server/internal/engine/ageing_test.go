package engine_test

import (
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// ADR 0036: children are born with different Health, and a Life that grows old is told its body wears and cannot
// keep its Health near the top. The bound comes from life.yml by hand: at 80 a typical Life's Health ceiling has
// fallen by 0.5 × 36 + 0.06 × 36 × 35 / 2 ≈ 56, and even the slowest wear (min_mult 0.4) takes 22 of it, so Health
// stays at 78 or below.
func TestEndowmentAndAgeing(t *testing.T) {
	t.Parallel()
	c := shippedBundle(t)
	// play runs seed with the first answer of every card until 80 or death; the birth Health, whether the ageing
	// line came, and the Health at 80 (-1 when the Life died before).
	play := func(seed uint64) (born int, told bool, at80 int) {
		l, err := engine.Start(c, seed, engine.Birth{Year: 1950, Territory: "usa"})
		if err != nil {
			t.Fatal(err)
		}
		born, at80 = -1, -1
		for l.Status() != engine.Dead && at80 < 0 {
			if d := l.Pending(); d != nil {
				if _, err := l.Choose(d.Choices[0].ID); err != nil {
					t.Fatal(err)
				}
				continue
			}
			for _, y := range l.Advance() {
				if born < 0 {
					born = y.Stats.Health
				}
				for _, e := range y.Entries {
					told = told || e.EventID == "ageing_"+content.StatHealth
				}
				if y.Age == 80 && l.Status() != engine.Dead {
					at80 = y.Stats.Health
				}
			}
		}
		return born, told, at80
	}
	first, _, _ := play(1)
	if _, ok := seedsearch.First(2, 40, func(seed uint64) bool { b, _, _ := play(seed); return b != first }); !ok {
		t.Fatalf("every Life of seeds 1–40 was born with Health %d: the endowment must spread it", first)
	}
	seed, ok := seedsearch.First(1, 400, func(seed uint64) bool { _, _, h := play(seed); return h >= 0 })
	if !ok {
		t.Fatal("no seeded Life reached 80")
	}
	_, told, h := play(seed)
	if !told || h > 78 {
		t.Fatalf("seed %d: a Life of 80 must have been told it is ageing (%v) and keep Health at 78 or below (%d)", seed, told, h)
	}
}
