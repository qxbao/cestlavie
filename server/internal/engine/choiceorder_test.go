package engine_test

import (
	"slices"
	"testing"

	"cestlavie/server/internal/engine"
)

// A card shows its choices in a shuffled order (ADR 0035), so the first one shown is not always the first one
// written; the order is a permutation of the declared choices, and a replay of the same log shows the same order.
func TestCardChoicesAreShownInAStableShuffledOrder(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	ids := func(cs []engine.ChoiceOption) []string {
		out := make([]string, len(cs))
		for i, o := range cs {
			out[i] = o.ID
		}
		return out
	}
	var shown [][]string
	moved, multi := 0, 0
	pick := func(d *engine.Decision) string {
		declared, seen := ids(d.Choices), ids(d.Shown())
		sorted, sortedSeen := slices.Sorted(slices.Values(declared)), slices.Sorted(slices.Values(seen))
		if !slices.Equal(sorted, sortedSeen) {
			t.Fatalf("card %s shows %q, not a reordering of %q", d.EventID, seen, declared)
		}
		if len(declared) > 1 {
			multi++
			if seen[0] != declared[0] {
				moved++
			}
		}
		shown = append(shown, seen)
		return seen[0]
	}
	_, log, _ := playSoul(t, c, 11, cycleBirth, false, pick)
	played := shown
	for seed := uint64(12); seed < 30; seed++ {
		playSoul(t, c, seed, cycleBirth, false, pick)
	}
	if multi < 20 || moved == 0 || moved == multi {
		t.Fatalf("%d of %d cards with several choices show another first choice; want some, not all", moved, multi)
	}
	k := len(log) / 2
	again, err := engine.ReplaySoul(c, 11, cycleBirth, log[:k])
	if err != nil {
		t.Fatal(err)
	}
	if again.Pending() == nil {
		again.Advance()
	}
	if got := ids(again.Pending().Shown()); !slices.Equal(got, played[k]) {
		t.Fatalf("the replayed card shows %q, the played one showed %q", got, played[k])
	}
}
