package engine_test

import (
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// anomalies counts the memory Anomaly cards the Soul's current Life has shown so far.
func (d *driver) anomalies() int {
	n := 0
	for _, s := range d.segs {
		for _, y := range s.Years {
			if y.Decision != nil && strings.HasPrefix(strings.TrimPrefix(y.Decision.EventID, "fx_"), "anomaly_") {
				n++
			}
		}
	}
	return n
}

// atPotion plays a Soul through its first Life and a few years of its Afterlife, opens the chosen Rebirth
// Gate and takes its first option: the Soul then stands before Meng Po's soup.
func atPotion(t *testing.T, c *content.Bundle, seed uint64) *driver {
	t.Helper()
	d := playToJudgment(t, c, seed, engine.Birth{Year: 1900, Territory: "vietnam_south"})
	if p := d.s.Pending().Picture; p == nil || p.Focal != "throne" {
		t.Fatalf("seed %d: Judgment must be staged on the judge's throne, got %+v", seed, p)
	}
	d.choose(engine.ChoiceContinue)
	d.tick(d.realm().DefaultPursuit().ID, 3)
	d.openGate()
	g := d.s.Gate()
	if g == nil || g.Forced {
		t.Fatalf("seed %d: the Soul must reach a chosen Rebirth Gate, got %+v", seed, g)
	}
	d.choose(g.Options[0].ID)
	if d.s.Stage() != engine.StagePotion {
		t.Fatalf("a chosen Gate of this Cosmology must end at the potion, got stage %s", d.s.Stage())
	}
	return d
}

// Meng Po's soup at the Rebirth Gate: drinking wipes the past-life memory, so the next Life meets no
// Anomaly; refusing keeps it at the cost of an Imprint, and the next Life can meet memory Anomalies.
func TestMengPoSoupWipesOrKeepsTheMemory(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	const seed = 5 // any fixture Life reaches the chosen Gate of the Underworld: no shipped card can move it (ADR 0014)
	p := atPotion(t, c, seed).s.Pending()
	if p.EventID != "potion" || len(p.Choices) != 2 || p.Choices[0].ID != engine.ChoiceDrink || p.Choices[1].ID != engine.ChoiceRefuse {
		t.Fatalf("the potion scene offers to drink or refuse: %+v", p)
	}

	// Drinking: the memory is gone and the next Life meets no Anomaly.
	d := atPotion(t, c, seed)
	d.choose(engine.ChoiceDrink)
	if d.s.Stage() != engine.StageLife || d.s.Memory() != 0 {
		t.Fatalf("after the soup the Soul is reborn without memory, got stage %s, memory %d", d.s.Stage(), d.s.Memory())
	}
	d.segs = nil
	d.until(engine.StageJudgment)
	if n := d.anomalies(); n != 0 {
		t.Fatalf("a Soul that drank the soup met %d memory Anomalies", n)
	}

	// Refusing: the memory is kept, the cost is an Imprint, and the next Life meets an Anomaly.
	d = atPotion(t, c, seed)
	d.choose(engine.ChoiceRefuse)
	for d.s.Stage() == engine.StageImprint { // never drop the cost itself
		pending := d.s.Pending()
		i := slices.IndexFunc(pending.Choices, func(o engine.ChoiceOption) bool { return o.ID != d.s.Arriving() })
		d.choose(pending.Choices[i].ID)
	}
	if d.s.Stage() != engine.StageLife || d.s.Memory() < 25 {
		t.Fatalf("refusing keeps the memory, got stage %s, memory %d", d.s.Stage(), d.s.Memory())
	}
	if !slices.ContainsFunc(d.s.Imprints(), func(h engine.HeldImprint) bool { return h.ID == "unquenched_memory" }) {
		t.Fatalf("refusing must cost the Imprint of the unquenched memory: %+v", d.s.Imprints())
	}
	d.segs = nil
	d.until(engine.StageJudgment)
	if n := d.anomalies(); n == 0 {
		t.Fatal("a Soul that kept its memory must meet a memory Anomaly in its next Life")
	}
}
