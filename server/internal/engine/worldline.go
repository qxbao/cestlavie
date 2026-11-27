package engine

import (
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

// activeAt lists the scenarios of a World Line bending a Territory in a year.
func activeAt(line []*content.Scenario, year int, territory string) []*content.Scenario {
	var out []*content.Scenario
	for _, s := range line {
		if s.Active(year, territory) {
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

// Kalpa returns the Kalpa the Life is lived in (1 = the first).
func (l *Life) Kalpa() int { return l.kalpa }

// WorldLine returns the ids of the scenarios of the Life's World Line, in content order.
func (l *Life) WorldLine() []string {
	out := make([]string, 0, len(l.worldLine))
	for _, s := range l.worldLine {
		out = append(out, s.ID)
	}
	return out
}

// Scenarios returns the World Line scenarios whose Territory and years overlap a Residence of this Life.
func (l *Life) Scenarios() []string {
	out := []string{}
	for _, s := range l.worldLine {
		if l.livedThrough(s) {
			out = append(out, s.ID)
		}
	}
	return out
}

func (l *Life) livedThrough(s *content.Scenario) bool {
	from := l.birthYear
	for _, departure := range l.departures {
		if s.Years[0] <= departure.year && s.Years[1] >= from && s.Touches(departure.territory) {
			return true
		}
		from = departure.year
	}
	return s.Years[0] <= l.money.Year && s.Years[1] >= from && s.Touches(l.terr.ID)
}

// eligibleScenario reports whether a scenario card may be drawn now.
func (l *Life) eligibleScenario(e *content.Event) bool {
	if e.Scenario == "" {
		return true
	}
	return slices.ContainsFunc(activeAt(l.worldLine, l.year, l.terr.ID), func(s *content.Scenario) bool { return s.ID == e.Scenario })
}
