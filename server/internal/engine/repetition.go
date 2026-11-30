package engine

import (
	"fmt"
	"maps"
	"slices"

	"cestlavie/server/content"
)

// Repetition control (ADR 0013, decision 2). The settings are content (life.yml `repetition`); nothing here
// reads the clock or iterates a map in a way that reaches the RNG, so a Life stays a function of its log.

// seenWeight is a card's draw weight, lowered when the Soul met the card in an earlier Life.
func (l *Life) seenWeight(id string, w float64) float64 {
	if r := l.c.Life.Repetition; r != nil && l.seenBefore[id] {
		return w * r.SeenWeight
	}
	return w
}

// drawWeight is a card's weight in the year's ordinary random draw: lowered when the Soul met it before, raised
// when the card belongs to the Life's main Pursuit or, less, to its secondary one (life.yml pursuit_weight).
func (l *Life) drawWeight(e *content.Event) float64 {
	w := e.Weight
	if !e.Recurring {
		w = l.seenWeight(e.ID, w)
	}
	if pw := l.c.Life.PursuitWeight; pw != nil && len(e.Pursuits) > 0 {
		switch {
		case slices.Contains(e.Pursuits, l.main):
			w *= pw.Main
		case l.second != "" && slices.Contains(e.Pursuits, l.second):
			w *= pw.Secondary
		}
	}
	for _, im := range l.imprintFx.order { // an Imprint may draw some cards more or less often (ADR 0022)
		w *= im.CardWeight(e.ID, e.Pursuits, e.Scene)
	}
	return w
}

// repeatOnChange reports whether a repeatable Moment is told again only when the Life's situation changed.
func (l *Life) repeatOnChange() bool {
	r := l.c.Life.Repetition
	return r != nil && r.MomentRepeat == "on_change"
}

// maxMoments is larger than any per-year Moment count.
const maxMoments = 1 << 10

// busyMomentCap is how many Moments a year may draw: a year that already holds `other_lines` lines or more
// (events, work, family and system lines drawn before the Moments) lets the small days pass quietly.
func (l *Life) busyMomentCap(otherLines int) int {
	r := l.c.Life.Repetition
	if r == nil || r.Busy.OtherLines == 0 || otherLines < r.Busy.OtherLines {
		return maxMoments
	}
	return r.Busy.MaxMoments
}

// smallAllowed reports whether another small card may be drawn: under the per-Life cap and past the cooldown.
func (l *Life) smallAllowed() bool {
	r := l.c.Life.Repetition
	if r == nil {
		return true
	}
	if l.smallDrawn >= r.Small.Cap {
		return false
	}
	return l.smallDrawn == 0 || l.year-l.smallLast >= r.Small.Cooldown
}

// stateSignature is a coarse summary of the Life's situation: the work, the Pursuit, the home, the debt, the
// people alive around the Life and each stat in bands of 25. A repeatable Moment told under one signature is
// not told again under the same one.
func (l *Life) stateSignature() string {
	job, rank := "", 0
	if l.work.job != nil {
		job, rank = l.work.job.ID, l.work.rank
	}
	alive := 0
	for _, f := range l.figures {
		if f.Alive {
			alive++
		}
	}
	s := l.stats
	return fmt.Sprintf("%s/%d/%s/%s/%s/%t/%d/%d.%d.%d.%d.%d.%d.%d.%d", job, rank, l.main, l.second, l.residenceKind, l.money.Debt > 0, alive,
		s.Health/25, s.Happiness/25, s.Relations/25, s.Knowledge/25, s.Power/25, s.Heat/25, s.Devotion/25, (s.Renown+100)/25) // Renown runs -100..100: shifted so infamy and fame fall in different bands
}

// seenWeight is an Afterlife card's draw weight, lowered when the Soul met the card in an earlier Life or Afterlife.
func (a *Afterlife) seenWeight(id string, w float64) float64 {
	if r := a.c.Life.Repetition; r != nil && a.seenBefore[id] {
		return w * r.SeenWeight
	}
	return w
}

// markSeen adds the cards of a finished Afterlife to the Soul's set of met cards.
func (a *Afterlife) markSeen(into map[string]bool) {
	maps.Copy(into, a.used)
	for _, st := range a.quests { // a started quest, for the Imprint Book's Hidden lines (ADR 0030)
		into["quest:"+st.q.ID] = true
	}
	for id := range a.momentLast {
		into[id] = true
	}
}

// markSeen adds the cards of a finished Life to the Soul's set of met cards.
func (l *Life) markSeen(into map[string]bool) {
	maps.Copy(into, l.used)
	for id := range l.momentLast {
		into[id] = true
	}
}
