package engine_test

import (
	"os"
	"slices"
	"testing"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// Rites (ADR 0029, content/rites.yml; fixture testdata/fixture-context): an adult of southern Vietnam who has lost a
// parent keeps the death anniversary (its line, and the money it costs), and once the Life stops keeping it the
// neglect line comes the next year with its Relations loss, also after a replay from the choice log.
func TestRitesKeptThenNeglected(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-context"))
	birth := engine.Birth{Year: 1930, Territory: "vietnam_south"}
	reaches := func(seed uint64) ([]string, bool) {
		s, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Error(err)
			return nil, false
		}
		return driveTo(t, s, nil, "fx_ctx_rites_stop")
	}
	seed, ok := seedsearch.First(1, 400, func(seed uint64) bool { _, ok := reaches(seed); return ok })
	if !ok {
		t.Fatal("no southern Life lost a parent as an adult and met the card")
	}
	log, _ := reaches(seed)
	log = append(log, "fx_rites_stop")
	s, err := engine.ReplaySoul(c, seed, birth, log)
	if err != nil {
		t.Fatal(err)
	}
	line := func(y engine.Year, id string) (engine.Entry, bool) {
		i := slices.IndexFunc(y.Entries, func(e engine.Entry) bool { return e.EventID == id })
		if i < 0 {
			return engine.Entry{}, false
		}
		return y.Entries[i], true
	}
	kept := slices.ContainsFunc(s.PlayedYears(), func(y engine.Year) bool {
		e, ok := line(y, "rite_gio_parents")
		return ok && e.MoneyChange < 0 && len(e.Effects) == 0
	})
	if !kept {
		t.Error("before stopping, the Life never kept the anniversary (a costed line)")
	}
	s.AdvanceToDecision()
	neglected := slices.ContainsFunc(s.PlayedYears(), func(y engine.Year) bool {
		e, ok := line(y, "rite_gio_parents")
		return ok && slices.Contains(e.Effects, engine.Effect{Stat: "relations", Delta: -2})
	})
	if !neglected {
		t.Error("after stopping, no year carried the neglect line with its Relations loss")
	}
}
