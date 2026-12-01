package content

import (
	"fmt"
	"math"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// Homesickness (ADR 0032, content/homesick.yml): how much a Life living outside its Territory of birth misses home.
// It is not stored: the engine sums the `terms` (numeric expressions over the Life's env: years here, years since the
// last visit home, parents left behind, age, home in the same Country…) and clamps the sum to 0–100. `when` reads it as `homesick`. The highest band reached takes its effects
// and writes one of its lines the year it is reached and every `every` years after. A closure says when the way home is shut for a Life
// (a partition, a war, a regime it fled); `when` reads the first one that holds as `home_closed`, and every spend
// row that goes home (`visit_home`, `move_to: origin`) is locked with its `why` meanwhile.

// HomesickFact is the id the homesickness band takes among the facts the player sees; facts.yml must not declare it.
const HomesickFact = "homesick"

// Homesick is the content of homesick.yml.
type Homesick struct {
	Terms    []HomesickTerm  `yaml:"terms"`
	Bands    []*HomesickBand `yaml:"bands"`
	Closures []*HomeClosure  `yaml:"closures"`
}

// HomesickTerm is one numeric expression added to the score.
type HomesickTerm struct {
	Value string `yaml:"value"`
	Note  string `yaml:"note"`
	prog  *vm.Program
}

// HomesickBand is a level of homesickness, from the score `from` up to the next band.
type HomesickBand struct {
	ID      string   `yaml:"id"`
	From    int      `yaml:"from"`
	Label   string   `yaml:"label"` // the line the Life's facts show while the band holds
	Effects Effects  `yaml:"effects"`
	Every   int      `yaml:"every"` // a line every this many years (the first year the band is reached too)
	Texts   []string `yaml:"texts"` // taken in turn by year, no draw
}

// HomeClosure shuts the way home while When holds.
type HomeClosure struct {
	ID   string `yaml:"id"`
	When string `yaml:"when"`
	Why  string `yaml:"why"` // the reason shown on a locked row
	when *vm.Program
}

// Score sums the terms over env (homesick itself reads 0 there), clamped to 0–100.
func (h *Homesick) Score(env Env) int {
	if h == nil {
		return 0
	}
	sum := 0.0
	for _, t := range h.Terms {
		out, err := run(t.prog, env)
		if err != nil {
			continue
		}
		switch v := out.(type) {
		case float64:
			sum += v
		case int:
			sum += float64(v)
		}
	}
	return int(math.Round(min(100, max(0, sum))))
}

// Band is the index of the highest band score reaches, or -1.
func (h *Homesick) Band(score int) int {
	if h == nil {
		return -1
	}
	at := -1
	for i, b := range h.Bands {
		if score >= b.From {
			at = i
		}
	}
	return at
}

// ClosedBy is the first closure that holds in env, or nil.
func (h *Homesick) ClosedBy(env Env) *HomeClosure {
	if h == nil {
		return nil
	}
	for _, c := range h.Closures {
		if matches(c.when, env) {
			return c
		}
	}
	return nil
}

// Closure returns the closure with this id, or nil.
func (h *Homesick) Closure(id string) *HomeClosure {
	if h == nil {
		return nil
	}
	for _, c := range h.Closures {
		if c.ID == id {
			return c
		}
	}
	return nil
}

func (b *Bundle) loadHomesick(raw []byte, bad func(error)) {
	if raw == nil {
		return
	}
	h := &Homesick{}
	if err := decode(raw, h); err != nil {
		bad(err)
		return
	}
	if len(h.Terms) == 0 {
		bad(fmt.Errorf("homesick needs terms"))
	}
	for i := range h.Terms {
		t := &h.Terms[i]
		if strings.Contains(t.Value, "homesick") {
			bad(fmt.Errorf("homesick term %d reads homesick itself", i))
			continue
		}
		var err error
		if t.prog, err = expr.Compile(t.Value, expr.Env(Env{}), expr.AsFloat64()); err != nil {
			bad(fmt.Errorf("homesick term %d: %w", i, err))
		}
	}
	seen := map[string]bool{}
	for i, band := range h.Bands {
		if band == nil || band.ID == "" || seen[band.ID] || band.Label == "" || len(band.Texts) == 0 || band.Every < 1 {
			bad(fmt.Errorf("homesick band %d needs a unique id, a label, texts and every >= 1", i))
			continue
		}
		seen[band.ID] = true
		if i > 0 && band.From <= h.Bands[i-1].From || band.From < 1 || band.From > 100 {
			bad(fmt.Errorf("homesick band %q: from must rise, within 1–100", band.ID))
		}
		for s := range band.Effects.Stats {
			if !validStat(s) {
				bad(fmt.Errorf("homesick band %q: unknown stat %q", band.ID, s))
			}
		}
	}
	for _, c := range h.Closures {
		if c == nil || c.ID == "" || seen[c.ID] || c.When == "" || c.Why == "" {
			bad(fmt.Errorf("a home closure needs a unique id, a when and a why"))
			continue
		}
		seen[c.ID] = true
		if strings.Contains(c.When, "homesick") || strings.Contains(c.When, "home_closed") {
			bad(fmt.Errorf("home closure %q reads homesick or home_closed, which are set after it", c.ID))
		}
		var err error
		if c.when, err = compileCond(c.When); err != nil {
			bad(fmt.Errorf("home closure %q: %w", c.ID, err))
		}
	}
	if b.Fact(HomesickFact) != nil {
		bad(fmt.Errorf("facts.yml must not declare %q: the homesickness band shows under that id", HomesickFact))
	}
	b.Homesick = h
}
