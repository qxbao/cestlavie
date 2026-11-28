package engine_test

import (
	"testing"

	"cestlavie/server/internal/engine"
)

// The material world by era (ADR 0013, decision 5): a village Life of 1930 has no electricity and no bank, so its
// savings sit as cash earning nothing; a town Life of 2010 has power and a phone and may use a bank's interest.
func TestMaterialWorldByEra(t *testing.T) {
	t.Parallel()
	c := shippedBundle(t)
	startIn := func(year int, territory, kind string) *engine.Life {
		t.Helper()
		for seed := uint64(1); seed <= 200; seed++ {
			life, err := engine.Start(c, seed, engine.Birth{Year: year, Territory: territory})
			if err != nil {
				t.Fatal(err)
			}
			if life.Residence().Kind == kind {
				return life
			}
		}
		t.Fatalf("no %s Life of %d in %s within 200 seeds", kind, year, territory)
		return nil
	}
	savings := func(life *engine.Life) (held engine.LifestyleOptionView, offered map[string]bool) {
		t.Helper()
		offered = map[string]bool{}
		for _, group := range life.Investments().Lifestyle {
			if group.ID != "savings" {
				continue
			}
			for _, o := range group.Options {
				offered[o.ID] = true
				if o.Selected {
					held = o
				}
			}
		}
		return held, offered
	}

	village := startIn(1930, "vietnam_north", "rural")
	if village.HomeHas()["electricity"] || village.HomeHas()["tv"] {
		t.Fatalf("a 1930 village home must have no electricity or TV: %v", village.HomeHas())
	}
	held, offered := savings(village)
	if held.ID != "cash" || held.Return != 0 || offered["bank"] || offered["bonds"] || offered["index"] || offered["picking"] {
		t.Fatalf("a 1930 village Life keeps cash and is offered no bank, bond or share: held %+v offered %v", held, offered)
	}

	town := startIn(2010, "usa", "urban")
	if !town.HomeHas()["electricity"] || !town.HomeHas()["mobile"] {
		t.Fatalf("a 2010 town home should have power and a mobile phone: %v", town.HomeHas())
	}
	held, offered = savings(town)
	if held.ID != "bank" || held.Return <= 0 {
		t.Fatalf("a 2010 town Life earns bank interest: held %+v offered %v", held, offered)
	}
}
