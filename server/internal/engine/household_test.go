package engine_test

import (
	"testing"

	"cestlavie/server/internal/engine"
)

// A child owns no money (ADR 0011): the household's wealth shows only as the family situation, and the Life's
// own Money begins with the gift on leaving home.
func TestChildOwnsNoMoneyUntilItLeavesHome(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	life, err := engine.Start(c, 7, engine.Birth{Year: 1984, Territory: "india"})
	if err != nil {
		t.Fatal(err)
	}
	var p played
	p.live(t, life, 6)
	if life.Status() == engine.Dead {
		t.Skip("the fixed-seed Life died young")
	}
	// The only money a child can own is what event cards gave it; the household's savings are not its own.
	var gifts float64
	for _, y := range p.years {
		for _, e := range y.Entries {
			gifts += max(0, e.MoneyChange)
		}
	}
	for _, e := range p.results {
		gifts += max(0, e.MoneyChange)
	}
	if m := life.Money(); m.NetWorth > gifts+1e-6 || m.HouseholdNetWorth <= 0 || !m.HouseholdIncome || m.LivesWithParents != (m.NetWorth == 0) {
		t.Fatalf("a 6-year-old owns only what cards gave it (%.2f) and lives on the household's money: %+v", gifts, m)
	}
	p.live(t, life, 19)
	if m := life.Money(); life.Status() != engine.Dead && (m.LivesWithParents || m.HouseholdIncome || m.NetWorth <= 0) {
		t.Fatalf("after leaving home the Life should own the gift and no household: %+v", m)
	}
}
