package engine_test

import (
	"slices"
	"testing"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// A year that brings a child (or another big event) is marked major with its kind, and a replay of the same
// seed marks the same years: the mark is derived from state, never from the RNG.
func TestMajorYearsAreMarkedAndReplayIdentically(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	played := func(seed uint64) map[int]string {
		l, err := engine.Start(c, seed, engine.Birth{Year: 1950, Territory: "vietnam_north"})
		if err != nil {
			t.Error(err)
			return nil
		}
		marked := map[int]string{}
		for range 120 {
			for _, y := range l.Advance() {
				if y.Major {
					marked[y.Year] = y.MajorKind
				}
			}
			p := l.Pending()
			if p == nil {
				break
			}
			if _, err := l.Choose(p.Choices[0].ID); err != nil {
				t.Error(err)
				return nil
			}
		}
		return marked
	}
	seed, ok := seedsearch.First(1, 50, func(seed uint64) bool { return len(played(seed)) > 0 })
	if !ok {
		t.Fatal("no whole Life brought a big event")
	}
	first, second := played(seed), played(seed)
	kinds := []string{engine.MajorDeath, engine.MajorIllness, engine.MajorChild, engine.MajorMarriage, engine.MajorDivorce, engine.MajorMigration}
	for year, kind := range first {
		if !slices.Contains(kinds, kind) || second[year] != kind {
			t.Fatalf("year %d: kind %q, replay %q", year, kind, second[year])
		}
	}
}
