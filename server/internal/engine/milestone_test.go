package engine_test

import (
	"os"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// The milestone cards ask "what life do you want?" and answer through the `pursuit` hook (ui-design §10): a
// Life meets the age-15 card and the age-18 card, and a Soul arriving in a Realm meets that Realm's card.
func TestPursuitMilestoneCards(t *testing.T) {
	t.Parallel()
	c, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	// A Life can die before 18, so the first seed whose Life reaches both cards is used.
	met := false
	for seed := uint64(1); seed <= 20 && !met; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{Year: 1990, Territory: "uk"})
		if err != nil {
			t.Fatal(err)
		}
		answer := func(cardID, choice string) bool {
			for l.Status() != engine.Dead {
				l.Advance()
				d := l.Pending()
				if d == nil {
					continue
				}
				if d.EventID == cardID {
					if _, err := l.Choose(choice); err != nil {
						t.Fatal(err)
					}
					return true
				}
				if _, err := l.Choose(d.Choices[0].ID); err != nil {
					t.Fatal(err)
				}
			}
			return false
		}
		if !answer("milestone_15", "trade") {
			continue
		}
		if main, _ := l.Pursuit(); main != "trade" {
			t.Fatalf("seed %d: after the age-15 card the Pursuit is %q, want trade", seed, main)
		}
		if !answer("milestone_18", "civil") {
			continue
		}
		if main, _ := l.Pursuit(); main != "civil" {
			t.Fatalf("seed %d: after the age-18 card the Pursuit is %q, want civil", seed, main)
		}
		met = true
	}
	if !met {
		t.Fatal("no seed's Life met both the age-15 and the age-18 card")
	}

	// A Soul that reaches a Realm with an arrival card is asked on arrival how it will spend its time there.
	for seed := uint64(1); seed <= 12; seed++ {
		s, err := engine.StartSoul(c, seed, engine.Birth{Year: 1900, Territory: "vietnam_north"})
		if err != nil {
			t.Fatal(err)
		}
		d := &driver{t: t, c: c, s: s}
		d.until(engine.StageAfterlife)
		card := content.MilestoneArrivePrefix + d.realm().ID
		if c.Event(card) == nil {
			continue
		}
		for range 8 { // a Role's quest card may come first
			if p := d.s.Pending(); p != nil {
				if p.EventID == card {
					return
				}
				d.choose(p.Choices[0].ID)
				continue
			}
			d.s.Advance()
		}
		t.Fatalf("seed %d: the Soul never met %s", seed, card)
	}
	t.Fatal("no seed reached a Realm with an arrival card")
}
