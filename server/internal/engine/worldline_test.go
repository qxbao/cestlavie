package engine_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// A Life that ends a scenario of its World Line ends it in its Territory from that year, for itself and for the
// next Life of the Soul, which still lives the years before it (ADR 0031).
func TestWorldLineShiftHoldsInLaterLives(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-context"))
	worldSeed, ok := seedsearch.First(1, 500, func(seed uint64) bool {
		return slices.ContainsFunc(engine.DrawWorldLine(c, seed, 1), func(s *content.Scenario) bool { return s.ID == "regional_war" })
	})
	if !ok {
		t.Fatal("no World Line drew the regional war")
	}
	birth := engine.Birth{Year: 1990, Territory: "china"}
	mods := func(shifts []engine.WorldShift, lifeNo int) engine.Mods {
		return engine.Mods{Kalpa: 1, WorldSeed: worldSeed, Shifts: shifts, LifeNo: lifeNo}
	}
	// rest plays the Life on and reports whether the war card after 2033 came; a Life that died before 2035 says
	// nothing (ok false).
	rest := func(l *engine.Life) (warAfter, ok bool) {
		if untilCard(t, l, "fx_ctx_world_after") {
			return true, true
		}
		return false, l.Year() >= 2035
	}

	var line string
	endWar := func(seed uint64) (l *engine.Life, warAfter, ok bool) {
		l = startKarmaLife(t, c, seed, birth, mods(nil, 1))
		if !untilCard(t, l, "fx_ctx_world_end") {
			return nil, false, false
		}
		entries, err := l.Choose("fx_world_end")
		if err != nil {
			t.Fatal(err)
		}
		line = entries[len(entries)-1].Text
		warAfter, ok = rest(l)
		return l, warAfter, ok
	}
	seed, ok := seedsearch.First(1, 300, func(seed uint64) bool { _, _, ok := endWar(seed); return ok })
	if !ok {
		t.Fatal("no Chinese Life reached 2035 after the treaty card")
	}
	first, warAfter, _ := endWar(seed)
	if !strings.Contains(line, "Thế tuyến đã xoay") || !strings.Contains(line, c.Scenario("regional_war").Name) {
		t.Errorf("the year line does not tell the Shift: %q", line)
	}
	if warAfter {
		t.Fatal("the war went on in the Life that ended it")
	}
	want := engine.WorldShift{Scenario: "regional_war", Territory: "china", Year: 2033, On: false, Life: 1}
	if got := first.Shifts(); len(got) != 1 || got[0] != want {
		t.Fatalf("Shifts = %v, want [%v]", got, want)
	}
	if !slices.ContainsFunc(first.Deeds(), func(d engine.Deed) bool { return d.Kind == content.DeedAvert }) {
		t.Error("ending the war recorded no avert_catastrophe Deed")
	}

	next := func(seed uint64) (warBefore, warAfter, ok bool) {
		l := startKarmaLife(t, c, seed, birth, mods(first.Shifts(), 2))
		if !untilCard(t, l, "fx_ctx_world_war") || l.Year() > 2032 {
			return false, false, false
		}
		if _, err := l.Choose("fx_world_wait"); err != nil {
			t.Fatal(err)
		}
		warAfter, ok = rest(l)
		return true, warAfter, ok
	}
	seed2, ok := seedsearch.First(1, 300, func(seed uint64) bool { _, _, ok := next(seed); return ok })
	if !ok {
		t.Fatal("no next Life lived the war before 2033 and reached 2035")
	}
	if _, warAfter, _ := next(seed2); warAfter {
		t.Error("the war came back after 2033 in the next Life of the Soul")
	}
}
