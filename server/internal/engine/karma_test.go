package engine_test

import (
	"os"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// The Karma Ledger (ADR 0028; fixture testdata/fixture-context): a debt written in one Life does not come due in it;
// carried into the next Life, the card that reads it comes, a Soul without past-life memory sees it only as
// forgotten, and the card's answer settles it.
func TestKarmaComesDueInALaterLife(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-context"))

	betrayed := func(seed uint64) (*engine.Life, bool) {
		l := startKarmaLife(t, c, seed, engine.Birth{Year: 1960, Territory: "france"}, engine.Mods{})
		if !untilCard(t, l, "fx_ctx_karma_make") {
			return nil, false
		}
		if _, err := l.Choose("fx_karma_betray"); err != nil {
			t.Fatal(err)
		}
		return l, true
	}
	seed, ok := seedsearch.First(1, 200, func(seed uint64) bool { _, ok := betrayed(seed); return ok })
	if !ok {
		t.Fatal("no French Life met the card that writes the debt")
	}
	first, _ := betrayed(seed)
	if untilCard(t, first, "fx_ctx_karma_due") {
		t.Fatal("the debt came due in the Life that made it")
	}
	if len(first.Karma()) != 1 {
		t.Fatalf("the ledger holds %v, want the one debt", first.Karma())
	}

	next := func(seed uint64, memory int) *engine.Life {
		return startKarmaLife(t, c, seed, engine.Birth{Year: 1950, Territory: "uk"},
			engine.Mods{Karma: first.Karma(), LifeNo: 2, Memory: memory})
	}
	if lines, forgotten := next(1, 0).KarmaLines(); len(lines) != 0 || forgotten != 1 {
		t.Errorf("without memory the debt must show only as forgotten: %v, %d", lines, forgotten)
	}
	if lines, _ := next(1, 40).KarmaLines(); len(lines) != 1 || !lines[0].Past {
		t.Errorf("with memory the debt must show as from an earlier Life: %v", lines)
	}
	seed2, ok := seedsearch.First(1, 200, func(seed uint64) bool { return untilCard(t, next(seed, 40), "fx_ctx_karma_due") })
	if !ok {
		t.Fatal("the debt never came due in a next Life")
	}
	second := next(seed2, 40)
	untilCard(t, second, "fx_ctx_karma_due")
	if _, err := second.Choose("fx_karma_amend"); err != nil {
		t.Fatal(err)
	}
	if len(second.Karma()) != 0 {
		t.Errorf("the answer did not settle the debt: %v", second.Karma())
	}
}

func startKarmaLife(t *testing.T, c *content.Bundle, seed uint64, b engine.Birth, m engine.Mods) *engine.Life {
	t.Helper()
	l, err := engine.StartWith(c, seed, b, m)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// untilCard plays a Life, answering every other card with its first choice, until the card id is pending.
func untilCard(t *testing.T, l *engine.Life, id string) bool {
	t.Helper()
	for range 150 {
		if l.Status() != engine.Running {
			return false
		}
		y := l.Advance()
		if len(y) == 0 {
			return false
		}
		if d := y[len(y)-1].Decision; d != nil {
			if d.EventID == id {
				return true
			}
			if _, err := l.Choose(d.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	return false
}
