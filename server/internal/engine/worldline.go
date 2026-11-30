package engine

import (
	"fmt"
	"slices"

	"cestlavie/server/content"
)

// DrawWorldLine draws the World Line of a Soul in a Kalpa: the scenarios of 2025–2075 that happen. It is a
// function of the Soul seed and the Kalpa number only, so every Life of the Soul in that Kalpa sees the same
// future. Every scenario takes one draw in content order, whether it happens or not.
func DrawWorldLine(c *content.Bundle, soulSeed uint64, kalpa int) []*content.Scenario {
	rng := newRand(mix(soulSeed, kalpa, 11))
	var out []*content.Scenario
	for _, s := range c.Scenarios {
		if rng.Float64() < s.Probability {
			out = append(out, s)
		}
	}
	return out
}

// WorldShift is a World Line Shift (ADR 0031): from Year on, Scenario is turned on or off in Territory. Life is the
// number of the Life that made it (1 = the first). A later Shift of the same scenario and Territory overrides it.
type WorldShift struct {
	Scenario  string `json:"scenario"`
	Territory string `json:"territory"`
	Year      int    `json:"year"`
	On        bool   `json:"on"`
	Life      int    `json:"life"`
}

// worldLine is a World Line as a Life lives it: the scenarios the Soul drew and the Shifts made on it, oldest first.
type worldLine struct {
	all    []*content.Scenario // every scenario, in content order
	drawn  []*content.Scenario
	shifts []worldShift
}

type worldShift struct {
	WorldShift
	s *content.Scenario
}

// newWorldLine joins a drawn World Line with the Shifts carried in. A Shift of a scenario no longer in the content
// is dropped: a Soul saved on older content replays on the current one (ADR 0018).
func newWorldLine(c *content.Bundle, drawn []*content.Scenario, shifts []WorldShift) worldLine {
	w := worldLine{all: c.Scenarios, drawn: drawn}
	for _, sh := range shifts {
		if s := c.Scenario(sh.Scenario); s != nil {
			w.shifts = append(w.shifts, worldShift{sh, s})
		}
	}
	return w
}

// on reports whether a scenario bends a Territory in a year: as drawn, then as the Shifts of that Territory that
// had happened by then say, the latest last. A scenario turned on bends the Territory inside its own window only,
// even one it did not touch.
func (w worldLine) on(s *content.Scenario, year int, territory string) bool {
	active := slices.Contains(w.drawn, s) && s.Active(year, territory)
	for _, sh := range w.shifts {
		if sh.s == s && sh.Territory == territory && sh.Year <= year {
			active = sh.On && year >= s.Years[0] && year <= s.Years[1]
		}
	}
	return active
}

// candidates lists, in content order, the scenarios that may bend some Territory: the drawn ones and those a Shift
// turned on.
func (w worldLine) candidates() []*content.Scenario {
	if len(w.shifts) == 0 {
		return w.drawn
	}
	var out []*content.Scenario
	for _, s := range w.all {
		if slices.Contains(w.drawn, s) || slices.ContainsFunc(w.shifts, func(sh worldShift) bool { return sh.s == s && sh.On }) {
			out = append(out, s)
		}
	}
	return out
}

// activeAt lists the scenarios of the World Line bending a Territory in a year, in content order.
func (w worldLine) activeAt(year int, territory string) []*content.Scenario {
	var out []*content.Scenario
	for _, s := range w.candidates() {
		if w.on(s, year, territory) {
			out = append(out, s)
		}
	}
	return out
}

// mortalityMult is the factor the scenarios of a year put on the death risk.
func mortalityMult(active []*content.Scenario) float64 {
	m := 1.0
	for _, s := range active {
		m *= s.Mod(content.ModMortality, 1)
	}
	return m
}

// hookWorld applies an outcome's world hook: a Shift in the Territory the Life lives in, from this year, and the
// Deed it records for Judgment.
func (l *Life) hookWorld(h *content.WorldHook, eventID string, e *Entry) {
	if h == nil {
		return
	}
	id, on := h.Avert, false
	if h.Provoke != "" {
		id, on = h.Provoke, true
	}
	s := l.c.Scenario(id)
	if s == nil { // the loader refuses it; kept for a hand-built bundle
		return
	}
	sh := WorldShift{Scenario: id, Territory: l.terr.ID, Year: l.year, On: on, Life: l.lifeNo}
	l.worldLine.shifts = append(l.worldLine.shifts, worldShift{sh, s})
	if deed := s.ShiftDeed(on); deed != "" {
		l.deeds = append(l.deeds, Deed{Year: l.year, Age: l.Age(), Kind: deed, EventID: eventID})
	}
	lines := map[string]string{"avert": l.c.ShiftLines.Avert, "end": l.c.ShiftLines.End, "provoke": l.c.ShiftLines.Provoke, "begin": l.c.ShiftLines.Begin}
	if line := lines[ShiftKind(s, sh)]; line != "" {
		e.Text = joinLines(e.Text, fmt.Sprintf(line, s.Name, l.terr.NameAt(l.year)))
	}
}

// ShiftKind names what a Shift did to its scenario: "avert" (off before its window), "end" (off inside it),
// "provoke" (on before it) or "begin" (on inside it).
func ShiftKind(s *content.Scenario, sh WorldShift) string {
	switch {
	case !sh.On && sh.Year < s.Years[0]:
		return "avert"
	case !sh.On:
		return "end"
	case sh.Year < s.Years[0]:
		return "provoke"
	}
	return "begin"
}

// setWorldEnv fills `world_now` and `world_ahead` (ADR 0031): which scenarios bend the Life's Territory this year,
// and which will in a later year of their window, Shifts included.
func (l *Life) setWorldEnv(env *content.Env, year int) {
	env.WorldNow = make(map[string]bool, len(l.c.Scenarios))
	env.WorldAhead = make(map[string]bool, len(l.c.Scenarios))
	for _, s := range l.c.Scenarios {
		first := max(year+1, s.Years[0])
		if !slices.ContainsFunc(l.worldLine.shifts, func(sh worldShift) bool { return sh.s == s && sh.Territory == l.terr.ID }) {
			drawn := slices.Contains(l.worldLine.drawn, s) && s.Touches(l.terr.ID)
			env.WorldNow[s.ID] = drawn && s.Active(year, l.terr.ID)
			env.WorldAhead[s.ID] = drawn && first <= s.Years[1]
			continue
		}
		env.WorldNow[s.ID] = l.worldLine.on(s, year, l.terr.ID)
		ahead := false
		for y := first; y <= s.Years[1] && !ahead; y++ {
			ahead = l.worldLine.on(s, y, l.terr.ID)
		}
		env.WorldAhead[s.ID] = ahead
	}
}

// Shifts returns the World Line Shifts the Life lives under, those carried in and those it made, oldest first.
func (l *Life) Shifts() []WorldShift {
	out := make([]WorldShift, 0, len(l.worldLine.shifts))
	for _, sh := range l.worldLine.shifts {
		out = append(out, sh.WorldShift)
	}
	return out
}

// Kalpa returns the Kalpa the Life is lived in (1 = the first).
func (l *Life) Kalpa() int { return l.kalpa }

// WorldLine returns the ids of the scenarios of the Life's World Line, in content order.
func (l *Life) WorldLine() []string {
	out := make([]string, 0, len(l.worldLine.drawn))
	for _, s := range l.worldLine.drawn {
		out = append(out, s.ID)
	}
	return out
}

// Scenarios returns the World Line scenarios that bent a Territory of this Life while it lived there.
func (l *Life) Scenarios() []string {
	out := []string{}
	for _, s := range l.worldLine.candidates() {
		if l.livedThrough(s) {
			out = append(out, s.ID)
		}
	}
	return out
}

func (l *Life) livedThrough(s *content.Scenario) bool {
	bent := func(territory string, from, to int) bool {
		for y := max(from, s.Years[0]); y <= min(to, s.Years[1]); y++ {
			if l.worldLine.on(s, y, territory) {
				return true
			}
		}
		return false
	}
	from := l.birthYear
	for _, departure := range l.departures {
		if bent(departure.territory, from, departure.year) {
			return true
		}
		from = departure.year
	}
	return bent(l.terr.ID, from, l.money.Year)
}

// eligibleScenario reports whether a scenario card may be drawn now.
func (l *Life) eligibleScenario(e *content.Event) bool {
	if e.Scenario == "" {
		return true
	}
	return slices.ContainsFunc(l.worldLine.activeAt(l.year, l.terr.ID), func(s *content.Scenario) bool { return s.ID == e.Scenario })
}
