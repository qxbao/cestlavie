package engine_test

import (
	"slices"
	"testing"

	"cestlavie/server/internal/engine"
)

// A Soul that declines every rebirth Offer is asked again on the Realm's schedule and then has the Gate forced on it
// (ADR 0022: the first Offer at year 5, again every 10 years, five declines allowed). A Gate forced this way leaves
// no second-death mark. The Soul holds no Role: a reigning Soul's declines would not count.
func TestRebirthOffersComeAgainThenTheGateIsForced(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	c.Afterlife.Roles = nil
	d := playToJudgment(t, c, roleSeed, roleBirth)
	d.choose(engine.ChoiceContinue)
	var asked []int
	for i := 0; i < 500 && d.s.Stage() == engine.StageAfterlife; i++ {
		if p := d.s.Pending(); p != nil {
			if p.EventID == "offer:rebirth" {
				asked = append(asked, d.s.Afterlife().Year())
			}
			d.choose(d.pick(p)) // the driver declines every Offer
			continue
		}
		d.tick(d.realm().DefaultPursuit().ID, 1)
	}
	if want := []int{5, 15, 25, 35, 45}; !slices.Equal(asked, want) {
		t.Fatalf("rebirth Offers came in Afterlife years %v, want %v", asked, want)
	}
	g := d.s.Gate()
	if d.s.Stage() != engine.StageGate || g == nil || !g.Forced || len(g.Options) != 1 || d.s.Afterlife().Year() != 55 {
		t.Fatalf("the sixth rebirth Offer must force the Gate in year 55, got stage %s, Gate %+v", d.s.Stage(), g)
	}
	d.choose(g.Options[0].ID)
	if slices.ContainsFunc(d.s.Imprints(), func(h engine.HeldImprint) bool { return h.ID == "shattered" }) {
		t.Fatalf("a Gate forced by declined Offers leaves no second-death mark: %+v", d.s.Imprints())
	}
}

// A rank's own Offer sends the Soul on an errand to another Realm with its Role kept, and the way back home is
// offered afterwards (ADR 0022).
func TestErrandOfferKeepsTheRole(t *testing.T) {
	t.Parallel()
	d := intoAfterlife(t, loadSandbox(t))
	d.toRank("clerk")
	d.goal = "errand:blessed" // the clerk is summoned to the Realm of bliss once its merit reaches 60
	d.tickUntil("shadow_wander", func() bool { return d.realm().ID == "blessed" })
	if r := d.s.Afterlife().Role(); r == nil || r.Rank != "clerk" {
		t.Fatalf("an errand keeps the Role: %+v", r)
	}
	d.goal = "return"
	d.tickUntil("blessed_rest", func() bool { return d.realm().ID == "shadow" })
	if r := d.s.Afterlife().Role(); r == nil || r.ID != "underworld_service" {
		t.Fatalf("the Soul comes home with its Role: %+v", r)
	}
}
