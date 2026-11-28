package content

import "regexp"

// Confinement (ADR 0015): a Life in prison or away on conscripted military service lives apart from its household,
// holds no job board, and draws only the cards and Moments written for that place. Both are Life facts that cards
// set and clear (facts.yml); the engine reads them for the `in_prison` and `in_service` conditions.
const (
	FactInPrison  = "in_prison"  // flag: the Life is serving a sentence
	FactInService = "in_service" // flag: the Life is away on conscripted service (a career soldier holds army_service instead)
)

// confinementRe finds the confinement conditions a `when` reads.
var confinementRe = regexp.MustCompile(`\b(in_prison|in_service)\b`)

// confinement records which confinement conditions a card's `when` names, so that the draw of a confined Life can
// keep the cards written for its place without evaluating every expression.
type confinement struct{ prison, service bool }

func confinementOf(when string) confinement {
	var c confinement
	for _, m := range confinementRe.FindAllString(when, -1) {
		switch m {
		case FactInPrison:
			c.prison = true
		case FactInService:
			c.service = true
		}
	}
	return c
}

// reads reports whether a card with this confinement may be drawn by a Life confined to place (FactInPrison or
// FactInService); every card may be drawn by a Life that is not confined (place "").
func (c confinement) reads(place string) bool {
	switch place {
	case FactInPrison:
		return c.prison
	case FactInService:
		return c.service
	}
	return true
}

// DrawableIn reports whether the random draw may offer the event to a Life confined to place ("" when free).
func (e *Event) DrawableIn(place string) bool { return e.confine.reads(place) }

// DrawableIn reports whether the Moment may come to a Life confined to place ("" when free).
func (m *Moment) DrawableIn(place string) bool { return m.confine.reads(place) }
