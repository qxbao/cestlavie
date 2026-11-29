package engine

import (
	"fmt"
	"strings"
)

// Safety (ADR 0013 decision 10).
//
// "Bớt cảnh nặng" is a Soul setting, and a recorded input like the Kin: it is part of the action log, so a replay
// rebuilds exactly the Life that was played. It is logged in two forms. The head form (`birth-gentle:on`) is the
// first entry of a new Soul, applied before any year runs. The later form (`gentle:on|off`) records a change of the
// setting at a decision: the Soul keeps it pending and applies it when that decision is answered, so the years
// after the answer are drawn under the new setting and every year before it under the old one, in live play and in
// replay alike. A heavy-tagged card or Moment (content `heavy`) is skipped while the setting is on; the draw of the
// rest is the ordinary one, so the Life stays a pure function of (seed, birth, content, log).

const (
	assistedStream = 0x3b9e5a1f77c2d804
	gentlePrefix   = "gentle:"
	birthGentlePfx = "birth-gentle:"
	gentleOn       = "on"
	gentleOff      = "off"
)

// GentleAction records a change of the "Bớt cảnh nặng" setting, applied when the next decision is answered.
func GentleAction(on bool) string { return gentlePrefix + onOff(on) }

// BirthGentleAction records the setting a new Soul starts with.
func BirthGentleAction(on bool) string { return birthGentlePfx + onOff(on) }

func onOff(on bool) string {
	if on {
		return gentleOn
	}
	return gentleOff
}

func parseOnOff(s string) (on, ok bool) {
	switch s {
	case gentleOn:
		return true, true
	case gentleOff:
		return false, true
	}
	return false, false
}

// parseGentleAction reads a `gentle:` entry.
func parseGentleAction(action string) (on, ok bool) {
	rest, found := strings.CutPrefix(action, gentlePrefix)
	if !found {
		return false, false
	}
	return parseOnOff(rest)
}

// parseBirthGentleAction reads a `birth-gentle:` entry.
func parseBirthGentleAction(action string) (on, ok bool) {
	rest, found := strings.CutPrefix(action, birthGentlePfx)
	if !found {
		return false, false
	}
	return parseOnOff(rest)
}

// skipHeavy reports whether a card or Moment with these heavy tags is skipped now.
func (l *Life) skipHeavy(tags []string) bool { return l.gentle && len(tags) > 0 }

// assistedLegal reports whether the Life lives where the law allows assisted dying this year. The law gives the
// share of the Territory's Lives that live under it; which Lives those are is one fixed draw per Life, so a rising
// share only ever adds Lives and the answer is the same at every read within a year.
func (l *Life) assistedLegal() bool {
	share := l.c.Life.AssistedDying.LawShare(l.terr.ID, l.year)
	if share <= 0 {
		return false
	}
	return newRand(mix(l.seed, 0, assistedStream)).Float64() < share
}

// planAssistedOffer schedules the assisted-dying card for the arc that has just been named, where the law may allow
// it. The card's own `when` decides at the due year whether it still holds.
func (l *Life) planAssistedOffer(namedIn int) {
	a := &l.c.Life.AssistedDying
	if a.Card == "" {
		return
	}
	l.plans = append(l.plans, plan{event: a.Card, year: namedIn + a.AfterYears})
}

// dieByChoice ends the Life with the cause the chosen outcome names. The death line is held back as the Life's
// final year: Soul.advance hands it to the client like any death, so the death screen plays as usual.
func (l *Life) dieByChoice(e Entry) []Entry {
	// The year was sealed when its card stopped it; recordDeath seals it again as the death year, so the first seal
	// is taken back and the year counts once in the Legacy happiness average.
	last := len(l.lifeHappiness) - 1
	l.happySum -= int(l.lifeHappiness[last])
	l.yearsSeen--
	l.lifeHappiness = l.lifeHappiness[:last]
	l.pending, l.cur = nil, nil
	y := Year{Year: l.year, Age: l.Age(), CardTerritory: l.terr.ID}
	y = l.recordDeath(y, e.death)
	l.finalYear = &y
	return []Entry{e}
}

// takeFinalYear returns the year of a death by choice once (nil when there is none to hand over).
func (l *Life) takeFinalYear() *Year {
	y := l.finalYear
	l.finalYear = nil
	if y != nil && l.rec != nil {
		*l.rec = append(*l.rec, *y)
	}
	return y
}

// Gentle reports whether the Soul's "Bớt cảnh nặng" setting is on, counting a change that waits for the next answer.
func (s *Soul) Gentle() bool {
	if s.gentlePending != nil {
		return *s.gentlePending
	}
	return s.gentle
}

// SetGentle sets the setting at once: for a new Soul, before its first year.
func (s *Soul) SetGentle(on bool) {
	s.gentle, s.gentlePending = on, nil
	if s.stage == StageLife {
		s.life.gentle = on
	}
}

// ChangeGentle records a change of the setting that takes effect when the pending decision is answered.
func (s *Soul) ChangeGentle(on bool) {
	if on == s.gentle {
		s.gentlePending = nil
		return
	}
	s.gentlePending = &on
}

// applyGentle makes a waiting change of the setting current (called when a decision is answered).
func (s *Soul) applyGentle() {
	if s.gentlePending != nil {
		s.SetGentle(*s.gentlePending)
	}
}

func (s *Soul) replayGentle(i int, id string) (bool, error) {
	if on, ok := parseBirthGentleAction(id); ok {
		if i != 0 {
			return true, fmt.Errorf("replay action #%d: birth-gentle is only the first entry", i)
		}
		s.SetGentle(on)
		return true, nil
	}
	if on, ok := parseGentleAction(id); ok {
		s.ChangeGentle(on)
		return true, nil
	}
	return false, nil
}
