package content

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

// PastEnd is the last year of the fixed past: authored scenarios only happen after it (the UN WPP baseline
// carries 2025–2075, the World Line bends it).
const PastEnd = 2025

// AllTerritories is the territory id a scenario uses when it touches every Territory.
const AllTerritories = "all"

// Modifier names of a scenario: what it does to the Territory–year data of its window.
const (
	ModMortality    = "mortality"     // multiplies the yearly death risk (0.2–5)
	ModBattleDeaths = "battle_deaths" // adds weight for combatant deaths (0–1)
	ModWarDeaths    = "war_deaths"    // adds weight for civilian war deaths (0–1)
	ModGDP          = "gdp"           // multiplies GDP per capita (0.2–3)
	ModGini         = "gini"          // adds to income inequality (−0.2–0.2)
	ModUnrest       = "unrest"        // adds to the unrest the cards read as `unrest` (0–1)
)

// modifierRange is the allowed range of each modifier.
var modifierRange = map[string][2]float64{
	ModMortality:    {0.2, 5},
	ModBattleDeaths: {0, 1},
	ModWarDeaths:    {0, 1},
	ModGDP:          {0.2, 3},
	ModGini:         {-0.2, 0.2},
	ModUnrest:       {0, 1},
}

// Scenario is an authored future of 2025–2075: it may happen (Probability), then bends the data of the
// Territories it touches inside its year window and brings its own event cards (events with `scenario: <id>`).
type Scenario struct {
	ID          string             `yaml:"id"`
	Name        string             `yaml:"name"`
	Text        string             `yaml:"text"`
	Probability float64            `yaml:"probability"`
	Years       [2]int             `yaml:"years"` // inclusive window
	Territories []string           `yaml:"territories"`
	Modifiers   map[string]float64 `yaml:"modifiers"`
	// Boon marks a scenario the world is better for (an abundance, a breakthrough): provoking it is a service and
	// averting it no crime, where provoking a bane is a dark Deed and averting it a good one (ADR 0031).
	Boon bool `yaml:"boon"`
}

// Touches reports whether the scenario reaches a Territory.
func (s *Scenario) Touches(territory string) bool {
	return slices.Contains(s.Territories, AllTerritories) || slices.Contains(s.Territories, territory)
}

// Active reports whether the scenario bends the given Territory in the given year.
func (s *Scenario) Active(year int, territory string) bool {
	return year >= s.Years[0] && year <= s.Years[1] && s.Touches(territory)
}

// Mod returns a modifier's value, or def when the scenario does not set it.
func (s *Scenario) Mod(name string, def float64) float64 {
	if v, ok := s.Modifiers[name]; ok {
		return v
	}
	return def
}

type futureFile struct {
	Scenarios  []*Scenario `yaml:"scenarios"`
	ShiftLines ShiftLines  `yaml:"shift_lines"`
}

// ShiftLines are the year lines of a World Line Shift (ADR 0031), Vietnamese, each with %[1]s for the scenario name
// and %[2]s for the Territory: averting one not begun, ending one under way, provoking one not begun yet, and
// provoking one whose window is open.
type ShiftLines struct {
	Avert   string `yaml:"avert"`
	End     string `yaml:"end"`
	Provoke string `yaml:"provoke"`
	Begin   string `yaml:"begin"`
}

// Scenario looks a scenario up by id (nil if unknown).
func (b *Bundle) Scenario(id string) *Scenario {
	for _, s := range b.Scenarios {
		if s.ID == id {
			return s
		}
	}
	return nil
}

// loadFuture parses and validates future/scenarios.yml. Scenarios keep file order: the World Line draw reads it.
func (b *Bundle) loadFuture(files map[string][]byte, add func(file string, err error)) {
	const name = "future/scenarios.yml"
	raw, ok := files[name]
	if !ok {
		add(name, errors.New("file missing"))
		return
	}
	var f futureFile
	if err := decode(raw, &f); err != nil {
		add(name, err)
		return
	}
	b.ShiftLines = f.ShiftLines
	if l := f.ShiftLines; l != (ShiftLines{}) {
		for _, line := range []string{l.Avert, l.End, l.Provoke, l.Begin} {
			if !strings.Contains(line, "%[1]s") || !strings.Contains(line, "%[2]s") {
				add(name, fmt.Errorf("shift_lines: every line needs %%[1]s (the scenario) and %%[2]s (the Territory): %q", line))
			}
		}
	}
	seen := map[string]bool{}
	for _, s := range f.Scenarios {
		bad := func(format string, a ...any) {
			add(name, fmt.Errorf("scenario %q: "+format, append([]any{s.ID}, a...)...))
		}
		switch {
		case s.ID == "" || strings.Contains(s.ID, ":"):
			bad("needs an id without ':'")
		case seen[s.ID]:
			bad("duplicate id")
		}
		seen[s.ID] = true
		if s.Name == "" || s.Text == "" {
			bad("needs a name and a text")
		}
		if math.IsNaN(s.Probability) || s.Probability <= 0 || s.Probability > 1 {
			bad("probability %v must be in (0,1]", s.Probability)
		}
		from, to := s.Years[0], s.Years[1]
		switch {
		case from <= PastEnd:
			bad("year window starts in %d: the past up to %d is fixed", from, PastEnd)
		case from > to:
			bad("year window starts in %d, after it ends in %d", from, to)
		case b.World != nil && b.World.To > 0 && to > b.World.To:
			bad("year window ends in %d, after the last timeline year %d", to, b.World.To)
		}
		if len(s.Territories) == 0 {
			bad("needs at least one Territory (or %q)", AllTerritories)
		}
		for _, t := range s.Territories {
			if t != AllTerritories && (b.World == nil || b.World.Territory(t) == nil) {
				bad("unknown Territory %q", t)
			}
		}
		for m, v := range s.Modifiers {
			r, known := modifierRange[m]
			switch {
			case !known:
				bad("unknown modifier %q", m)
			case math.IsNaN(v) || v < r[0] || v > r[1]:
				bad("modifier %s=%v is outside [%v,%v]", m, v, r[0], r[1])
			}
		}
		b.Scenarios = append(b.Scenarios, s)
	}
	if len(b.Scenarios) == 0 {
		add(name, errors.New("no scenarios"))
	}
}

// World Line Shift (ADR 0031): an outcome bends the Soul's World Line in the Territory the Life lives in, from the
// year it plays. `avert` turns a scenario off there from that year (before its window: it never comes; inside it:
// it ends early); `provoke` turns it on there from that year to the end of its own window, whether or not the World
// Line drew it. The Shift holds for the rest of the Life and every later Life of the Soul until the Kalpa turns.

// WorldHook is the `world` outcome hook.
type WorldHook struct {
	Avert   string `yaml:"avert"`
	Provoke string `yaml:"provoke"`
}

// The Deeds a World Line Shift records for Judgment (ADR 0002); life.yml must declare them.
const (
	DeedAvert   = "avert_catastrophe"
	DeedProvoke = "provoke_catastrophe"
	DeedService = "service"
)

// ShiftDeed is the Deed a Shift of the scenario records: averting a bane is avert_catastrophe and provoking it
// provoke_catastrophe; provoking a boon is a service and averting it records nothing ("").
func (s *Scenario) ShiftDeed(provoke bool) string {
	switch {
	case s.Boon && provoke:
		return DeedService
	case s.Boon:
		return ""
	case provoke:
		return DeedProvoke
	}
	return DeedAvert
}

// checkWorldHook validates an outcome's world hook.
func (b *Bundle) checkWorldHook(h *WorldHook, afterlife bool) error {
	if h == nil {
		return nil
	}
	id := h.Avert + h.Provoke
	var deed string
	if s := b.Scenario(id); s != nil {
		deed = s.ShiftDeed(h.Provoke != "")
	}
	switch {
	case afterlife:
		return errors.New("world requires a Life card")
	case (h.Avert == "") == (h.Provoke == ""):
		return errors.New("world needs exactly one of avert or provoke")
	case b.Scenario(id) == nil:
		return fmt.Errorf("broken reference world scenario %q", id)
	case deed != "" && !slices.Contains(b.Life.Deeds, deed):
		return fmt.Errorf("world needs the Deed %q in life.yml deeds", deed)
	}
	return nil
}
