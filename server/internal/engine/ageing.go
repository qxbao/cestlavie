package engine

import (
	"math"

	"cestlavie/server/content"
)

// Endowment and ageing (ADR 0036, life.yml `endowment` and `ageing`). At birth each Life draws an offset of its
// starting Health and Knowledge from its own stream; from middle age the ceiling of both falls a little more each
// year, faster or slower by the birth offset and the life the Life leads. A gain cannot lift a stat past its
// ceiling, and a stat above it is pulled down to it at the start of the year.

// endowmentStream is the salt of the birth draws of the endowment, apart from every other stream.
const endowmentStream = 0x6a09e667f3bcc909

// drawEndowment draws the birth offsets in the fixed order of content.AgeingStats (two draws each, whether or not
// the stat has a spread) and sets the facts that name a marked one.
func (l *Life) drawEndowment(incomeFifth int) {
	e := l.c.Life.Endowment
	if e == nil {
		return
	}
	rng := l.workRand(l.birthYear, endowmentStream)
	for _, stat := range content.AgeingStats {
		u1, u2 := rng.Float64(), rng.Float64()
		s := e.Stats[stat]
		if s == nil {
			continue
		}
		off := s.Offset(u1, u2, incomeFifth)
		if off == 0 {
			continue
		}
		if l.endowment == nil {
			l.endowment = map[string]int{}
		}
		l.endowment[stat] = off
		l.apply(stat, off)
		for _, f := range s.Facts {
			if f.Above > 0 && off >= f.Above || f.Below < 0 && off <= f.Below {
				l.setFacts(&content.FactHook{SetValues: map[string]string{f.Fact: f.Value}})
				break
			}
		}
	}
}

// ceiling is the highest the stat may reach now (100 for a stat that does not age).
func (l *Life) ceiling(stat string) int {
	a := l.c.Life.Ageing
	if a == nil || l.wear == nil {
		return 100
	}
	s := a.Stats[stat]
	if s == nil {
		return 100
	}
	return max(s.Floor, 100-int(math.Round(l.wear[stat])))
}

// ageStats wears the ceilings for the year the Life turns age and pulls a stat above its ceiling down to it; the first
// year a ceiling cuts a stat writes the stat's line.
func (l *Life) ageStats(age int) []Entry {
	a := l.c.Life.Ageing
	if a == nil {
		return nil
	}
	var out []Entry
	var env content.Env
	ready := false
	for _, stat := range content.AgeingStats {
		s := a.Stats[stat]
		if s == nil || age < s.Onset {
			continue
		}
		if !ready {
			env, ready = l.env(), true
		}
		if l.wear == nil {
			l.wear = map[string]float64{}
		}
		l.wear[stat] += s.Wear(age, l.endowment[stat], env)
		p := l.stats.ptr(stat)
		if c := l.ceiling(stat); *p > c {
			*p = c
			if l.agedTold == nil {
				l.agedTold = map[string]bool{}
			}
			if !l.agedTold[stat] {
				l.agedTold[stat] = true
				out = append(out, Entry{EventID: "ageing_" + stat, Text: s.Text, Kind: KindSystem, Tone: content.ToneHard})
			}
		}
	}
	return out
}

// healthReference is the Health the mortality tables expect of a Life at age: the starting Health, or the ceiling
// a typical Life has worn down to by then, whichever is lower. Only Health below it raises the hazard, so ageing
// does not count the years twice.
func (l *Life) healthReference(age int) int {
	ref := l.c.Life.StartStats[content.StatHealth]
	if a := l.c.Life.Ageing; a != nil {
		if s := a.Stats[content.StatHealth]; s != nil {
			ref = min(ref, s.TypicalCeiling(age))
		}
	}
	return ref
}
