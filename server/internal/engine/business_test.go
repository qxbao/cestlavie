package engine_test

import (
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

func shippedBundle(t *testing.T) *content.Bundle {
	t.Helper()
	c, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// A business starts from the free plan row, the offer card fits it to the Life, and every later step (type, payment,
// staff, then the actions of the Cơ nghiệp card) is a choice in the log, so the Life replays exactly.
func TestBusinessFromPlanRowReplays(t *testing.T) {
	t.Parallel()
	c := shippedBundle(t)
	birth := engine.Birth{Year: 1985, Territory: "usa"}
	for seed := uint64(1); seed <= 40; seed++ {
		life, err := engine.Start(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		var p played
		p.live(t, life, 22)
		if life.Status() == engine.Dead {
			continue
		}
		i := slices.IndexFunc(life.Investments().Options, func(o engine.SpendOption) bool { return o.ID == "explore_business" })
		if i < 0 || !life.Investments().Options[i].Plan {
			t.Fatal("the plan row must be offered to an adult")
		}
		plan := life.Investments().Options[i].ChoiceID
		if _, err := life.Choose(plan); err != nil {
			t.Fatal(err)
		}
		log := append(slices.Clone(p.log), plan)
		p = played{}
		p.live(t, life, 27) // the first option answers each card: the first type, savings or loan, with staff
		log = append(log, p.log...)
		if life.Status() == engine.Dead || len(life.Investments().Businesses) == 0 {
			continue // this Life died or found nothing it could pay for: another seed
		}
		for _, a := range life.Investments().Businesses[0].Actions {
			if a.Verb == "expand" && a.Enabled {
				if _, err := life.Choose(a.ChoiceID); err != nil {
					t.Fatal(err)
				}
				log = append(log, a.ChoiceID)
				break
			}
		}
		p = played{}
		p.live(t, life, life.Age()+3)
		log = append(log, p.log...)
		replay, err := engine.Replay(c, seed, birth, log)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(replay.Investments(), life.Investments()) || replay.Money() != life.Money() {
			t.Fatal("the business did not replay")
		}
		return
	}
	t.Fatal("no seed opened a business from the plan row")
}

// A one-person shop of the first size has no buyer for the business itself: its sale brings only the fittings and
// stock (business_rules.small_sale_rate), and the sell action says so.
func TestSmallShopSellsOnlyFittingsAndStock(t *testing.T) {
	t.Parallel()
	c := shippedBundle(t)
	rules := c.Investment.BusinessRules
	birth := engine.Birth{Year: 1985, Territory: "usa"}
	for seed := uint64(1); seed <= 60; seed++ {
		life, err := engine.Start(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		var p played
		p.live(t, life, 22)
		i := slices.IndexFunc(life.Investments().Options, func(o engine.SpendOption) bool { return o.ID == "explore_business" })
		if life.Status() == engine.Dead || i < 0 {
			continue
		}
		if _, err := life.Choose(life.Investments().Options[i].ChoiceID); err != nil {
			t.Fatal(err)
		}
		for life.Status() != engine.Dead && life.Age() < 27 && len(life.Investments().Businesses) == 0 {
			life.Advance()
			if life.Status() == engine.Dead {
				break
			}
			d := life.Pending()
			pick := d.Choices[0].ID
			for _, ch := range d.Choices {
				if ch.Label == "Tự làm một mình" {
					pick = ch.ID
				}
			}
			if _, err := life.Choose(pick); err != nil {
				t.Fatal(err)
			}
		}
		if life.Status() == engine.Dead || len(life.Investments().Businesses) == 0 {
			continue
		}
		b := life.Investments().Businesses[0]
		if b.Scale != 1 || b.Staff != 0 {
			continue
		}
		for _, a := range b.Actions {
			if a.Verb == "sell" {
				if a.Title != rules.SmallSaleTitle || math.Abs(a.Amount-b.Value*rules.SmallSaleRate) > 1e-6 {
					t.Fatalf("a small shop's sale = %q %.4f, want %q %.4f", a.Title, a.Amount, rules.SmallSaleTitle, b.Value*rules.SmallSaleRate)
				}
				return
			}
		}
	}
	t.Fatal("no seed opened a one-person shop")
}

// Mở rộng multiplies Scale by business_rules.expand_factor (half the step when it falls short) and locks both scale
// actions for the rest of the year with a reason; the next year Thu hẹp divides Scale back and pays money out
// (ADR 0021).
func TestBusinessScalesUpAndDown(t *testing.T) {
	t.Parallel()
	c := shippedBundle(t)
	rules := c.Investment.BusinessRules
	birth := engine.Birth{Year: 1985, Territory: "usa"}
	action := func(b engine.BusinessHolding, verb string) engine.BusinessAction {
		for _, a := range b.Actions {
			if a.Verb == verb {
				return a
			}
		}
		t.Fatalf("no %s action", verb)
		return engine.BusinessAction{}
	}
	for seed := uint64(1); seed <= 60; seed++ {
		life, err := engine.Start(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		var p played
		p.live(t, life, 22)
		i := slices.IndexFunc(life.Investments().Options, func(o engine.SpendOption) bool { return o.ID == "explore_business" })
		if life.Status() == engine.Dead || i < 0 {
			continue
		}
		if _, err := life.Choose(life.Investments().Options[i].ChoiceID); err != nil {
			t.Fatal(err)
		}
		p = played{}
		p.live(t, life, 24)
		if life.Status() == engine.Dead || len(life.Investments().Businesses) == 0 {
			continue
		}
		b := life.Investments().Businesses[0]
		if b.Scale <= 1 {
			if a := action(b, "shrink"); a.Enabled || a.Reason != rules.Locked.Smallest {
				t.Fatalf("Thu hẹp of a one-person shop = %v %q, want locked with %q", a.Enabled, a.Reason, rules.Locked.Smallest)
			}
		}
		grow := action(b, "expand")
		if !grow.Enabled {
			continue
		}
		before := b.Scale
		if _, err := life.Choose(grow.ChoiceID); err != nil {
			t.Fatal(err)
		}
		b = life.Investments().Businesses[0]
		full, half := before*rules.ExpandFactor, before*(1+(rules.ExpandFactor-1)/2)
		if math.Abs(b.Scale-full) > 1e-9 && math.Abs(b.Scale-half) > 1e-9 {
			t.Fatalf("Mở rộng took Scale %.3f to %.3f, want %.3f or %.3f", before, b.Scale, full, half)
		}
		for _, verb := range []string{"expand", "shrink"} {
			if a := action(b, verb); a.Enabled || a.Reason != rules.Locked.ScaledThisYear {
				t.Fatalf("%s after Mở rộng = %v %q, want locked with %q", verb, a.Enabled, a.Reason, rules.Locked.ScaledThisYear)
			}
		}
		life.Advance()
		for life.Status() != engine.Dead && life.Pending() != nil {
			if _, err := life.Choose(life.Pending().Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
		if life.Status() == engine.Dead || len(life.Investments().Businesses) == 0 {
			continue
		}
		b = life.Investments().Businesses[0]
		shrink, scale, savings := action(b, "shrink"), b.Scale, life.Money().Savings
		if !shrink.Enabled {
			continue
		}
		if _, err := life.Choose(shrink.ChoiceID); err != nil {
			t.Fatal(err)
		}
		b = life.Investments().Businesses[0]
		if want := max(1, scale/rules.ExpandFactor); math.Abs(b.Scale-want) > 1e-9 || life.Money().Savings <= savings {
			t.Fatalf("Thu hẹp: Scale %.3f -> %.3f (want %.3f), savings %.0f -> %.0f (want more)", scale, b.Scale, want, savings, life.Money().Savings)
		}
		return
	}
	t.Fatal("no seed opened, grew and shrank a business")
}

// Spend & invest carries exact deltas, a group key per variant and the "Lối sống" settings, all replayable.
func TestSpendOptionsCarryDeltasGroupsAndLifestyle(t *testing.T) {
	t.Parallel()
	c := shippedBundle(t)
	birth := engine.Birth{Year: 1985, Territory: "usa"}
	life, err := engine.Start(c, 3, birth)
	if err != nil {
		t.Fatal(err)
	}
	var p played
	p.live(t, life, 24)
	view := life.Investments()
	var trip, delta bool
	for _, o := range view.Options {
		trip = trip || strings.HasPrefix(o.Group, "trip") && o.Variant != ""
		for _, e := range o.Effects {
			delta = delta || e.Delta != 0 && (e.Delta > 0) == (e.Direction > 0)
		}
	}
	if !trip || !delta {
		t.Fatalf("the options should have a grouped trip and exact deltas: %+v", view.Options)
	}
	if len(view.Lifestyle) < 4 || len(view.Autos) == 0 {
		t.Fatalf("expected the Lối sống groups and automatic spends: %d groups, %d autos", len(view.Lifestyle), len(view.Autos))
	}
	var choices []string
	for _, g := range view.Lifestyle {
		if g.ID == "diet" {
			for _, o := range g.Options {
				if !o.Selected && o.ID == "light" {
					choices = append(choices, o.ChoiceID)
				}
			}
		}
	}
	choices = append(choices, view.Autos[0].ChoiceID)
	for _, id := range choices {
		if _, err := life.Choose(id); err != nil {
			t.Fatal(err)
		}
	}
	log := append(slices.Clone(p.log), choices...)
	var q played
	q.live(t, life, 30)
	log = append(log, q.log...)
	replay, err := engine.Replay(c, 3, birth, log)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replay.Investments(), life.Investments()) || replay.Money() != life.Money() {
		t.Fatal("the settings did not replay")
	}
	if !slices.ContainsFunc(life.Investments().Lifestyle, func(g engine.LifestyleView) bool {
		return g.ID == "diet" && slices.ContainsFunc(g.Options, func(o engine.LifestyleOptionView) bool { return o.ID == "light" && o.Selected })
	}) {
		t.Fatal("the chosen diet should be marked as selected")
	}
}
