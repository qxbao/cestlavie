package engine

import "cestlavie/server/content"

// Homesickness (ADR 0032, content/homesick.yml): a Life living outside its Territory of birth misses home. The score
// is derived from the env, so it adds no state but the year of the last visit home; the yearly step below gives the
// band reached its effects and line, and the band is shown beside the Life facts. No draw: replay rebuilds it.
//
// A year builds its env thousands of times, and summing the terms and closures each time doubled the cost of a Life
// abroad, so the values are worked out at fixed points of the engine (the start of each year, a change of facts, a
// move, a trip home) and reused by every env of that year and Territory until the next one. A Figure who dies or
// arrives mid-year shows in the next year's score. An env asked for another year or place computes its own values
// without keeping them, so a view the client asks for between two actions changes nothing a replay would not see.

// awayCache holds the homesickness values of one year in one Territory (ok false: not worked out yet).
type awayCache struct {
	ok           bool
	year         int
	terr         string
	near         bool
	visit, score int
	closed       string
}

// setAwayEnv fills homesick, home_near, home_visit and home_closed for a Life living away (all zero at home). It runs
// last in envAt: the closures and terms read the whole env, but never homesick or home_closed.
func (l *Life) setAwayEnv(env *content.Env) {
	if !env.Abroad {
		return
	}
	if a := l.away; a.ok && a.year == env.Year && a.terr == l.terr.ID {
		env.HomeNear, env.HomeVisit, env.HomeClosed, env.Homesick = a.near, a.visit, a.closed, a.score
		return
	}
	if home := l.c.World.Territory(l.origin.Territory); home != nil {
		env.HomeNear = home.Country == l.terr.Country
	}
	env.HomeVisit = env.YearsHere
	if l.homeVisit > 0 {
		env.HomeVisit = min(env.HomeVisit, env.Year-l.homeVisit)
	}
	if c := l.c.Homesick.ClosedBy(*env); c != nil {
		env.HomeClosed = c.ID
	}
	env.Homesick = l.c.Homesick.Score(*env)
}

// refreshAway works the year's homesickness values out again and keeps them (see awayCache).
func (l *Life) refreshAway() {
	l.away = awayCache{}
	if l.c.Homesick == nil || l.terr == nil || l.terr.ID == l.origin.Territory {
		return
	}
	env := l.envAt(l.year)
	l.away = awayCache{ok: true, year: env.Year, terr: l.terr.ID, near: env.HomeNear, visit: env.HomeVisit, score: env.Homesick, closed: env.HomeClosed}
}

// visitHome records a trip home (a `visit_home` outcome or spend row) of a Life living away.
func (l *Life) visitHome(on bool, year int) {
	if on && l.terr.ID != l.origin.Territory {
		l.homeVisit = year
		l.refreshAway()
	}
}

// missHome settles the year's homesickness: the band reached is shown with the facts, and it takes its effects and
// writes one of its lines the year it is first reached (or rises) and every `every` years while it holds. A confined
// Life keeps its band but takes nothing.
func (l *Life) missHome() []Entry {
	h := l.c.Homesick
	if h == nil {
		return nil
	}
	env := l.env()
	band := -1
	if env.Abroad {
		band = h.Band(env.Homesick)
	}
	rose := band+1 > l.homesickBand
	if band+1 != l.homesickBand {
		l.homesickBand = band + 1
		l.factsDirty = true
	}
	if band < 0 || l.confinement() != "" {
		return nil
	}
	b := h.Bands[band]
	if !rose && l.homesickLine != 0 && l.year-l.homesickLine < b.Every {
		return nil
	}
	l.homesickLine = l.year
	e := Entry{EventID: "homesick_" + b.ID, Text: b.Texts[l.year%len(b.Texts)], Kind: "system", Tone: "hard"}
	for _, s := range sortedKeys(b.Effects.Stats) {
		l.apply(s, b.Effects.Stats[s])
		e.Effects = append(e.Effects, Effect{Stat: s, Delta: b.Effects.Stats[s]})
	}
	return []Entry{e}
}

// homesickView is the band held now as the player reads it among the facts.
func (l *Life) homesickView() (FactView, bool) {
	h := l.c.Homesick
	if h == nil || l.homesickBand == 0 || l.terr.ID == l.origin.Territory || l.homesickBand > len(h.Bands) {
		return FactView{}, false
	}
	b := h.Bands[l.homesickBand-1]
	return FactView{ID: content.HomesickFact, Label: b.Label, Value: b.ID}, true
}
