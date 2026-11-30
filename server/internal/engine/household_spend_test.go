package engine_test

import (
	"slices"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// A spend asked of the parents (household: true) is affordable for a child by the household's wealth, not its own
// (empty) money: the household pays it and the child's own money does not move.
func TestHouseholdSpendIsPaidByTheParents(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	c.Investment.Spends = append(slices.Clone(c.Investment.Spends), content.Spend{
		ID: "fx_tutoring", Title: "Học thêm", Text: "Bố mẹ cho bạn đi học thêm.", Price: 2, MaxPerYear: 1, Household: true,
		Effects: content.Effects{Stats: map[string]int{content.StatKnowledge: 3}},
	})
	paid, refused := false, false
	for seed := uint64(1); seed <= 60 && !(paid && refused); seed++ {
		life, err := engine.Start(c, seed, engine.Birth{Year: 2035, Territory: "france"})
		if err != nil {
			t.Fatal(err)
		}
		for life.Status() != engine.Dead && life.Pending() == nil {
			life.Advance()
		}
		if d := life.Pending(); life.Status() == engine.Dead || d.EventID != "fx_passage_childhood" || life.Money().NetWorth != 0 {
			continue
		}
		opts := life.Investments().Options
		i := slices.IndexFunc(opts, func(o engine.SpendOption) bool { return o.ID == "fx_tutoring" })
		if i < 0 {
			t.Fatal("the household spend must be offered to a child")
		}
		home, price := life.Money().HouseholdNetWorth, opts[i].Price
		if opts[i].Affordable != (home >= price) {
			t.Fatalf("seed %d: affordable %v with household %.0f and price %.0f", seed, opts[i].Affordable, home, price)
		}
		if !opts[i].Affordable {
			refused = true
			continue
		}
		knowledge := life.Stats().Knowledge
		if _, err := life.Choose(opts[i].ChoiceID); err != nil {
			t.Fatal(err)
		}
		if life.Money().NetWorth != 0 || life.Money().HouseholdNetWorth > home-price+1e-6 || life.Stats().Knowledge <= knowledge {
			t.Fatalf("seed %d: own money %.0f, household %.0f -> %.0f, knowledge %d -> %d", seed,
				life.Money().NetWorth, home, life.Money().HouseholdNetWorth, knowledge, life.Stats().Knowledge)
		}
		paid = true
	}
	if !paid || !refused {
		t.Fatalf("want a household that pays and one that cannot (paid %v, refused %v)", paid, refused)
	}
}
