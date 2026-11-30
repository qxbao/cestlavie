package content

import (
	"fmt"

	"github.com/expr-lang/expr/vm"
)

// Rites (ADR 0029, content/rites.yml): the yearly duties of kin and village where ancestors are honoured (the death
// anniversaries of parents, a spouse or a child, the clan's ancestral hall). Each year a rite whose `when` holds costs
// its share of a year's median income (the household pays while the Life lives at home) and writes its line the
// first year and every `every` years after; a Life whose `neglect` holds pays nothing and takes the neglect effects
// and line instead.

// Rite is one yearly duty.
type Rite struct {
	ID          string   `yaml:"id"`
	Territories []string `yaml:"territories"`
	When        string   `yaml:"when"`
	Cost        float64  `yaml:"cost"`  // years of the Territory-year's median income
	Every       int      `yaml:"every"` // the line comes the first year and every this many years after (0: only once)
	Text        string   `yaml:"text"`
	Neglect     string   `yaml:"neglect"` // a condition: the Life no longer keeps the rite
	NeglectText string   `yaml:"neglect_text"`
	NeglectFx   Effects  `yaml:"neglect_effects"`

	when, neglect *vm.Program
}

// Holds reports whether the rite is due in env (its Territory, its `when`).
func (r *Rite) Holds(territory string, env Env) bool {
	return containsStr(r.Territories, territory) && holds(r.when, env)
}

// Neglected reports whether the Life no longer keeps the rite.
func (r *Rite) Neglected(env Env) bool { return r.neglect != nil && holds(r.neglect, env) }

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func (b *Bundle) loadRites(raw []byte, bad func(error)) {
	if raw == nil {
		return
	}
	var f struct {
		Rites []*Rite `yaml:"rites"`
	}
	if err := decode(raw, &f); err != nil {
		bad(err)
		return
	}
	seen := map[string]bool{}
	for _, r := range f.Rites {
		if r == nil || r.ID == "" || seen[r.ID] {
			bad(fmt.Errorf("a rite needs a unique id"))
			continue
		}
		seen[r.ID] = true
		if len(r.Territories) == 0 || r.When == "" || r.Text == "" || r.Cost < 0 || r.Cost > 1 || r.Every < 0 {
			bad(fmt.Errorf("rite %q needs Territories, a when, a text, a cost in [0, 1] and every >= 0", r.ID))
		}
		for _, t := range r.Territories {
			if b.World.Territory(t) == nil {
				bad(fmt.Errorf("rite %q: unknown Territory %q", r.ID, t))
			}
		}
		var err error
		if r.when, err = compileCond(r.When); err != nil {
			bad(fmt.Errorf("rite %q when: %w", r.ID, err))
		}
		if r.Neglect != "" {
			if r.neglect, err = compileCond(r.Neglect); err != nil {
				bad(fmt.Errorf("rite %q neglect: %w", r.ID, err))
			}
			if r.NeglectText == "" {
				bad(fmt.Errorf("rite %q: a neglect condition needs a neglect_text", r.ID))
			}
		}
		b.Rites = append(b.Rites, r)
	}
}
