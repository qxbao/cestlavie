package engine_test

import (
	"slices"
	"testing"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// ADR 0037: an unplanned pregnancy is a card, and ending it is offered only where the law allowed it — in the
// United States between Roe (1973) and Dobbs (2022), never in Indonesia. The chance is raised so the card comes.
func TestUnplannedPregnancyCardFollowsTheLaw(t *testing.T) {
	t.Parallel()
	c := shippedBundle(t)
	u := *c.Life.Figures.Unplanned
	u.Rates = slices.Clone(u.Rates)
	for i := range u.Rates {
		u.Rates[i].Chance = 0.5
	}
	c.Life.Figures.Unplanned = &u
	// card plays seed born in 1975 in territory, first answer everywhere, until the unplanned card comes (before
	// 2022); its choice ids, or nil.
	card := func(seed uint64, territory string) []string {
		l, err := engine.Start(c, seed, engine.Birth{Year: 1975, Territory: territory})
		if err != nil {
			t.Fatal(err)
		}
		for l.Status() != engine.Dead && l.Year() < 2022 {
			if d := l.Pending(); d != nil {
				if d.EventID == u.Event {
					var ids []string
					for _, ch := range d.Choices {
						ids = append(ids, ch.ID)
					}
					return ids
				}
				if _, err := l.Choose(d.Choices[0].ID); err != nil {
					t.Fatal(err)
				}
				continue
			}
			l.Advance()
		}
		return nil
	}
	for _, tc := range []struct {
		territory string
		end       bool
	}{{"usa", true}, {"indonesia", false}} {
		seed, ok := seedsearch.First(1, 200, func(seed uint64) bool { return card(seed, tc.territory) != nil })
		if !ok {
			t.Fatalf("%s: no seeded Life met an unplanned pregnancy", tc.territory)
		}
		ids := card(seed, tc.territory)
		if slices.Contains(ids, "end") != tc.end || !slices.Contains(ids, "keep") {
			t.Fatalf("%s seed %d: the card offers %v; ending it must be offered: %v", tc.territory, seed, ids, tc.end)
		}
	}
}
