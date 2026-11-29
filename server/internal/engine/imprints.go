package engine

import (
	"errors"
	"fmt"

	"cestlavie/server/content"
)

var errImprintLate = errors.New("a starting Imprint is only set before anything happened in the first Life")

func errImprint(id string) error {
	return fmt.Errorf("imprint %q is not one a new Soul can start with", id)
}

// imprintFx is what the Imprints a Life carries do through it (ADR 0022): Skill growth and Heat gain in percent,
// with the fractions carried from year to year so a small yearly gain still feels the boost.
type imprintFx struct {
	held       map[string]bool
	order      []*content.Imprint // the held Imprints in the order the Soul holds them (card weights apply in it)
	growth     map[string]int     // percent by Skill
	heat       int                // percent
	skillCarry map[string]float64
	heatCarry  float64
}

// carryImprints takes the Imprints into the Life: their lasting effects, their Temperament and Gifts, and the
// mortality hazard they shift.
func (l *Life) carryImprints(ids []string) {
	fx := imprintFx{held: map[string]bool{}, growth: map[string]int{}, skillCarry: map[string]float64{}}
	mortality := 0
	for _, id := range ids {
		im := l.c.Afterlife.Imprint(id)
		if im == nil {
			continue
		}
		fx.held[id] = true
		fx.order = append(fx.order, im)
		for _, s := range sortedKeys(im.SkillGrowth) {
			fx.growth[s] += im.SkillGrowth[s]
		}
		fx.heat += im.Heat
		mortality += im.Mortality
		l.applyGateTraits(im.Temperament, im.Gifts)
	}
	l.imprintFx = fx
	l.hazard *= max(0.1, 1+float64(mortality)/100)
}

// boosted adds the percent boost to a positive yearly gain, carrying the fraction to the next one.
func (l *Life) boosted(carry *float64, d, percent int) int {
	if d <= 0 || percent == 0 {
		return d
	}
	x := float64(d)*float64(percent)/100 + *carry
	extra := int(x)
	*carry = x - float64(extra)
	return max(0, d+extra)
}

// growSkill applies a yearly Skill gain (a Pursuit, a Focus, a job, an Office), boosted by the Imprints.
func (l *Life) growSkill(skill string, d int) {
	if d > 0 {
		c := l.imprintFx.skillCarry[skill]
		d = l.boosted(&c, d, l.imprintFx.growth[skill])
		if l.imprintFx.skillCarry != nil {
			l.imprintFx.skillCarry[skill] = c
		}
	}
	l.skills[skill] = max(0, min(100, l.skills[skill]+d))
}

// heldImprints is the `imprint` map the conditions read.
func heldImprints(ids []string) map[string]bool {
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}

// imprintMods adds the birth changes of the held Imprints to m.
func imprintMods(c *content.Bundle, held []HeldImprint, m *Mods) {
	for _, h := range held {
		im := c.Afterlife.Imprint(h.ID)
		m.Money += im.Start.Money
		for k, v := range im.Start.Stats {
			m.Stats[k] += v
		}
		for k, v := range im.Skills {
			m.Skills[k] += v
		}
		m.Imprints = append(m.Imprints, h.ID)
	}
}

// birthImprintPfx records the Imprint a new Soul starts with (the Imprint Book, ADR 0022).
const birthImprintPfx = "birth-imprint:"

// BirthImprintAction is the log entry of the Imprint a new Soul starts with.
func BirthImprintAction(id string) string { return birthImprintPfx + id }

// SetBirthImprint gives a new Soul, before anything happened in its first Life, an Imprint to start with: the first
// Life is born again from the same seed and birth, carrying it.
func (s *Soul) SetBirthImprint(id string) error {
	im := s.c.Afterlife.Imprint(id)
	switch {
	case im == nil || !im.CanPick():
		return errImprint(id)
	case s.lives != 1 || s.stage != StageLife || s.life.year != s.life.birthYear || len(s.imprints) > 0:
		return errImprintLate
	}
	s.imprints = []HeldImprint{{ID: im.ID, Left: im.Lives}}
	if im.WipeMemory {
		s.memory = 0
	}
	o := s.life.Origin()
	m := Mods{Stats: map[string]int{}, Skills: map[string]int{}, Gentle: s.gentle, FamiliarAge: -1}
	imprintMods(s.c, s.imprints, &m)
	l, err := StartWith(s.c, s.life.seed, Birth{Year: o.Year, Territory: o.Territory, Name: s.life.identity.override}, m)
	if err != nil {
		return err
	}
	l.familiarAge = s.life.familiarAge
	s.life = l
	s.wireTrace()
	return nil
}
