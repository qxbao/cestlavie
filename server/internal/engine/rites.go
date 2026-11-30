package engine

// Rites (ADR 0029, content/rites.yml): the yearly duties of kin where ancestors are honoured. A due rite costs its
// share of a year's median income (the household's purse while the Life lives at home, its own after) and writes its
// line the first year it is kept and every `every` years after; a Life that neglects it pays nothing and takes the
// neglect effects and line every year. No draw: replay rebuilds it.

// keepRites settles the year's rites and returns their lines.
func (l *Life) keepRites() []Entry {
	if len(l.c.Rites) == 0 {
		return nil
	}
	env := l.env()
	var out []Entry
	for _, r := range l.c.Rites {
		// The family altar travels with an emigrant: a Life abroad keeps the rites of its Territory of birth too
		// (playtest 2026-12-01: parents who died while the Life lived in the USA had no anniversary at all).
		if !r.Holds(l.terr.ID, env) && !(env.Abroad && r.Holds(l.origin.Territory, env)) {
			continue
		}
		if r.Neglected(env) {
			e := Entry{EventID: "rite_" + r.ID, Text: r.NeglectText, Kind: "system", Tone: "hard"}
			for _, s := range sortedKeys(r.NeglectFx.Stats) {
				l.apply(s, r.NeglectFx.Stats[s])
				e.Effects = append(e.Effects, Effect{Stat: s, Delta: r.NeglectFx.Stats[s]})
			}
			out = append(out, e)
			continue
		}
		cost := r.Cost * l.market.medianIncome
		if !l.atHome() && l.money.Savings <= 0 {
			// A house with nothing left keeps the rite with a bowl of rice and a stick of incense, not on credit
			// (2026-12-01 playtest: rites kept adding to a debt that was already eating the essentials).
			cost = 0
		}
		if l.atHome() {
			l.household.wealth = max(0, l.household.wealth-cost)
			l.syncWealth()
		} else {
			l.changeMoney(-cost)
		}
		if l.riteYears == nil {
			l.riteYears = map[string]int{}
		}
		kept := l.riteYears[r.ID]
		l.riteYears[r.ID] = kept + 1
		if kept == 0 || r.Every > 0 && kept%r.Every == 0 {
			out = append(out, Entry{EventID: "rite_" + r.ID, Text: r.Text, Kind: "system", MoneyChange: -cost})
		}
	}
	return out
}
