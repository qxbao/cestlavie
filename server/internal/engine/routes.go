package engine

import "cestlavie/server/content"

// routeStream is the random stream of the route board draw (ADR 0016), apart from the card and outcome rolls.
const routeStream = 0x5be0cd19137e2179

// routeOffers draws the routes the route board offers this year (ADR 0016): among the table routes open to the
// Life, at most Routes.Offers, each picked with the weight of the real flow from where the Life lives to the
// destination. It is a function of the Life's seed, year and state, so a choice is checked against the same draw.
func (l *Life) routeOffers(e *content.Event, env content.Env) map[string]bool {
	type cand struct {
		id string
		w  float64
	}
	var cands []cand
	var total float64
	for i := range e.Choices {
		c := &e.Choices[i]
		if !e.IsRouteChoice(c.ID) || !c.Available(env) {
			continue
		}
		if r := l.c.Route(c.ID); r != nil {
			w := l.c.FlowWeight(r, l.terr, l.year)
			cands = append(cands, cand{c.ID, w})
			total += w
		}
	}
	offers := map[string]bool{}
	rng := l.workRand(l.year, routeStream)
	for len(offers) < l.c.Routes.Offers && len(cands) > 0 {
		x, pick := rng.Float64()*total, len(cands)-1
		for i, c := range cands {
			if x < c.w {
				pick = i
				break
			}
			x -= c.w
		}
		offers[cands[pick].id] = true
		total -= cands[pick].w
		cands = append(cands[:pick], cands[pick+1:]...)
	}
	return offers
}

// offered reports whether choice c of card e may be shown and taken: every authored choice may, a table route only
// if this year's draw offers it.
func (l *Life) offered(e *content.Event, c *content.Choice, offers map[string]bool) bool {
	return !e.IsRouteChoice(c.ID) || offers[c.ID]
}

// boardOffers is routeOffers for the route board card and nil for any other card.
func (l *Life) boardOffers(e *content.Event, env content.Env) map[string]bool {
	if e.ID != content.RouteBoardID || l.c.Routes == nil {
		return nil
	}
	return l.routeOffers(e, env)
}
