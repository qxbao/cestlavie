package content

import (
	"fmt"
	"math"
	"slices"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// AdaptedStats are the stats that fade back toward a baseline (hedonic adaptation, ADR 0013). Health is out of
// scope (illness has its own arcs); Knowledge and Devotion are built up, they do not fade.
var AdaptedStats = []string{StatHappiness, StatRelations}

// Adaptation configures the yearly drift of Happiness and Relations toward a baseline (life.yml `adaptation`).
// The engine documents the formula where it applies it (`adaptStats`).
type Adaptation struct {
	Stats map[string]*AdaptedStat `yaml:"stats"`
}

// AdaptedStat is the drift of one stat. Each year the gap between the stat and its baseline closes by GainFade
// (the stat is above the baseline) or LossRecovery (below it), so a gain fades faster than a loss heals.
type AdaptedStat struct {
	Baseline     int     `yaml:"baseline"`
	GainFade     float64 `yaml:"gain_fade"`
	LossRecovery float64 `yaml:"loss_recovery"`
	// Shifts move the baseline by Delta while When holds. They read lasting state only (`temperament`, `focus`,
	// `bond`, `alive`, `facts`, `fact_age`), never what happened this year.
	Shifts []*BaselineShift `yaml:"shifts"`
}

// BaselineShift is one conditional move of a baseline.
type BaselineShift struct {
	When    string `yaml:"when"`
	Delta   int    `yaml:"delta"`
	program *vm.Program
}

// BaselineIn is the level the stat returns to in env: the base plus every shift that holds, kept within 0–100.
func (a *AdaptedStat) BaselineIn(env Env) int {
	v := a.Baseline
	var boxed any = env // boxed once: each shift would otherwise copy the whole Env
	for _, s := range a.Shifts {
		if out, err := run(s.program, boxed); err == nil && out == true {
			v += s.Delta
		}
	}
	return max(0, min(100, v))
}

// Drift returns the stat after one year of adaptation toward baseline (rounded, never past it).
func (a *AdaptedStat) Drift(v, baseline int) int {
	switch {
	case v > baseline:
		return v - int(math.Round(float64(v-baseline)*a.GainFade))
	case v < baseline:
		return v + int(math.Round(float64(baseline-v)*a.LossRecovery))
	}
	return v
}

func (b *Bundle) checkAdaptation(a *Adaptation, bad func(string, ...any)) {
	if a == nil {
		return
	}
	for id, s := range a.Stats {
		if !slices.Contains(AdaptedStats, id) || s == nil {
			bad("adaptation: only %v can adapt, not %q", AdaptedStats, id)
			continue
		}
		if s.Baseline < 0 || s.Baseline > 100 {
			bad("adaptation.%s: baseline %d is outside [0,100]", id, s.Baseline)
		}
		if s.GainFade <= 0 || s.GainFade > 1 || s.LossRecovery <= 0 || s.LossRecovery > 1 {
			bad("adaptation.%s: gain_fade and loss_recovery must be within (0,1]", id)
		}
		for i, sh := range s.Shifts {
			where := fmt.Sprintf("adaptation.%s.shifts[%d]", id, i)
			prog, err := expr.Compile(sh.When, expr.Env(Env{}), expr.AsBool())
			if err != nil {
				bad("%s: when expression %q is invalid: %v", where, sh.When, err)
				continue
			}
			sh.program = prog
			for _, err := range b.checkFactRefs(where, sh.When) {
				bad("%v", err)
			}
		}
	}
}
