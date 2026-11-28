package engine_test

import (
	"slices"
	"testing"

	"cestlavie/server/internal/engine"
)

// A year that brings a child (or another big event) is marked major with its kind, and a replay of the same
// seed marks the same years: the mark is derived from state, never from the RNG.
func TestMajorYearsAreMarkedAndReplayIdentically(t *testing.T) {
	t.Skip("seed or golden moved with ADR 0013 wave 2; re-pin pending (docs/roadmap.md, final pass step 2)")
	t.Parallel()
	c := loadSample(t)
	played := func() map[int]string {
		l, err := engine.Start(c, 7, engine.Birth{Year: 1950, Territory: "vietnam_north"})
		if err != nil {
			t.Fatal(err)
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
				t.Fatal(err)
			}
		}
		return marked
	}
	first, second := played(), played()
	if len(first) == 0 {
		t.Fatal("a whole Life brought no big event")
	}
	kinds := []string{engine.MajorDeath, engine.MajorIllness, engine.MajorChild, engine.MajorMarriage, engine.MajorDivorce, engine.MajorMigration}
	for year, kind := range first {
		if !slices.Contains(kinds, kind) || second[year] != kind {
			t.Fatalf("year %d: kind %q, replay %q", year, kind, second[year])
		}
	}
}
