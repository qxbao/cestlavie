package content

import (
	"fmt"
	"math"
	"slices"

	"github.com/expr-lang/expr/vm"
)

// AgeingStats are the stats a Life is born with a share of its own (Endowment) and that wear with age (Ageing),
// ADR 0036.
var AgeingStats = []string{StatHealth, StatKnowledge}

// Endowment spreads the starting Health and Knowledge between Lives (life.yml `endowment`, ADR 0036): some
// children are born sturdier or quicker than others. The offsets are drawn once at birth.
type Endowment struct {
	Stats map[string]*EndowmentStat `yaml:"stats"`
}

// EndowmentStat is the birth spread of one stat:
//
//	offset = round((u1 + u2 - 1) × spread + (income_fifth - 3) × fifth)
//
// with u1, u2 uniform in [0,1) (a triangular draw: most children near the middle, few at the edges). Facts set a
// value fact when the offset reaches a threshold, so the Sổ Nam Tào names a marked endowment and cards may read it.
type EndowmentStat struct {
	Spread float64         `yaml:"spread"`
	Fifth  float64         `yaml:"fifth"` // the pull of the family's income fifth (nutrition, care at birth)
	Facts  []EndowmentFact `yaml:"facts"`
}

// EndowmentFact sets Fact to Value when the offset is at least Above (Above > 0) or at most Below (Below < 0).
type EndowmentFact struct {
	Fact  string `yaml:"fact"`
	Value string `yaml:"value"`
	Above int    `yaml:"above"`
	Below int    `yaml:"below"`
}

// Offset is the birth offset of the stat for the draws u1, u2 and the family's income fifth (1–5).
func (s *EndowmentStat) Offset(u1, u2 float64, incomeFifth int) int {
	return int(math.Round((u1+u2-1)*s.Spread + float64(incomeFifth-3)*s.Fifth))
}

// Ageing lowers the ceiling of Health and Knowledge with age (life.yml `ageing`, ADR 0036).
type Ageing struct {
	Stats map[string]*AgeingStat `yaml:"stats"`
}

// AgeingStat is the wear of one stat. From Onset on, the stat's ceiling (100 at first) falls each year by
//
//	(base + accel × (age − onset)) × mult
//
// where mult is the product of the Mods that hold, times (1 − offset × constitution) for the Life's birth
// offset of this stat (a sturdy body wears slower), never below MinMult. The ceiling stays at or above Floor;
// a stat above its ceiling is pulled down to it. Text is the line of the first year the ceiling cuts the stat.
type AgeingStat struct {
	Onset        int         `yaml:"onset"`
	Base         float64     `yaml:"base"`
	Accel        float64     `yaml:"accel"`
	Floor        int         `yaml:"floor"`
	Constitution float64     `yaml:"constitution"`
	MinMult      float64     `yaml:"min_mult"`
	Mods         []AgeingMod `yaml:"mods"`
	Text         string      `yaml:"text"`
}

// AgeingMod scales the wear of a year while When holds (lifestyle, wealth, Focus…).
type AgeingMod struct {
	When    string  `yaml:"when"`
	Mult    float64 `yaml:"mult"`
	program *vm.Program
}

// Wear is the drop of the ceiling in a year at age, for the Life's birth offset of the stat, in env.
func (s *AgeingStat) Wear(age, offset int, env Env) float64 {
	if age < s.Onset {
		return 0
	}
	mult := 1 - float64(offset)*s.Constitution
	var boxed any = env
	for i := range s.Mods {
		if out, err := run(s.Mods[i].program, boxed); err == nil && out == true {
			mult *= s.Mods[i].Mult
		}
	}
	return (s.Base + s.Accel*float64(age-s.Onset)) * math.Max(mult, s.MinMult)
}

// TypicalCeiling is the ceiling at age of a Life whose wear multiplier is 1 all along: the level the mortality
// tables already expect at that age, so the engine weighs only Health below it.
func (s *AgeingStat) TypicalCeiling(age int) int {
	if age < s.Onset {
		return 100
	}
	n := float64(age - s.Onset + 1)
	wear := s.Base*n + s.Accel*n*(n-1)/2
	return max(s.Floor, 100-int(math.Round(wear)))
}

func (b *Bundle) checkAgeing(bad func(string, ...any)) {
	if e := b.Life.Endowment; e != nil {
		for id, s := range e.Stats {
			if !slices.Contains(AgeingStats, id) || s == nil {
				bad("endowment: only %v have a birth spread, not %q", AgeingStats, id)
				continue
			}
			if s.Spread < 0 || s.Spread > 40 || math.Abs(s.Fifth) > 10 {
				bad("endowment.%s: spread must be within [0,40] and |fifth| at most 10", id)
			}
			for i, f := range s.Facts {
				def := b.Fact(f.Fact)
				if def == nil || !slices.ContainsFunc(def.Values, func(v FactValue) bool { return v.ID == f.Value }) || (f.Above > 0) == (f.Below < 0) {
					bad("endowment.%s.facts[%d]: needs a declared value fact, one of its values and either above > 0 or below < 0", id, i)
				}
			}
		}
	}
	a := b.Life.Ageing
	if a == nil {
		return
	}
	for id, s := range a.Stats {
		if !slices.Contains(AgeingStats, id) || s == nil {
			bad("ageing: only %v wear with age, not %q", AgeingStats, id)
			continue
		}
		if s.Onset < 18 || s.Base < 0 || s.Accel < 0 || s.Floor < 1 || s.Floor > 100 || s.Constitution < 0 || s.Constitution > 0.05 ||
			s.MinMult <= 0 || s.MinMult > 1 || s.Text == "" {
			bad("ageing.%s: onset >= 18, base and accel >= 0, floor in [1,100], constitution in [0,0.05], min_mult in (0,1] and a text", id)
		}
		for i := range s.Mods {
			m := &s.Mods[i]
			where := fmt.Sprintf("ageing.%s.mods[%d]", id, i)
			if !(m.Mult > 0) || math.IsInf(m.Mult, 0) {
				bad("%s: mult must be > 0", where)
			}
			prog, err := compileCond(m.When)
			if err != nil {
				bad("%s: when expression %q is invalid: %v", where, m.When, err)
				continue
			}
			m.program = prog
			for _, err := range b.checkFactRefs(where, m.When) {
				bad("%v", err)
			}
		}
	}
}
