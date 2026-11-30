package engine_test

import (
	"strings"
	"testing"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// A Conversion is never silent: the outcome that changes the Life's Faith says which Faith it now follows.
func TestConversionOutcomeNamesNewFaith(t *testing.T) {
	c := loadSample(t)
	seed, ok := seedsearch.First(1, 300, func(seed uint64) bool {
		d := newDriver(t, c, seed, engine.Birth{Year: 2002, Territory: "india"})
		for i := 0; i < 10000 && d.s.Stage() == engine.StageLife && !d.s.Closed(); i++ {
			if p := d.s.Pending(); p != nil {
				before := d.s.Life().Faith()
				entries := d.choose(d.pick(p))
				if after := d.s.Life().Faith(); after != before {
					for _, e := range entries {
						if strings.Contains(e.Text, "Từ nay bạn theo ") {
							return true
						}
					}
					t.Errorf("seed %d: Faith %s -> %s without a ledger line: %v", seed, before, after, entries)
					return true
				}
				continue
			}
			d.s.AdvanceToDecision()
		}
		return false
	})
	if !ok {
		t.Skip("no seed in range converts an Indian Life")
	}
	_ = seed
}
