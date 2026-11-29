package engine

import (
	"cestlavie/server/content"
	"cestlavie/server/internal/fmath"
)

// Illness arcs, chronic conditions, check-ups and social ties in mortality (ADR 0013 decision 4). All rates are
// content data (life.yml `illness`, `mortality_modifiers.social_ties`). A long-illness death draw becomes an arc
// instead of a sudden death; while it is active it raises the yearly death chance and fixes the cause. The state
// is the Life facts plus illnessSince and chronicHidden, so a replay from the choice log rebuilds it. Every draw
// comes from a stream of its own and the Life's main RNG is untouched.

const (
	illnessStream = 0x5a3c1e97b2d40f68
	chronicStream = 0x7e21b09d4c35a8f1
)

// activeDisease is the disease of the arc the Life is in (nil when none).
func (l *Life) activeDisease() *content.Disease {
	id := l.facts[content.FactIllness]
	if id == "" {
		return nil
	}
	return l.c.Life.Illness.Disease(id)
}

// heldOption reports whether the Life holds the lifestyle option now.
func (l *Life) heldOption(group, option string) bool {
	if l.investment.lifestyle[group] == option {
		return true
	}
	g := l.c.Investment.Lifestyle
	for i := range g {
		if g[i].ID == group {
			_, chosen := l.investment.lifestyle[group]
			return !chosen && g[i].Default == option
		}
	}
	return false
}

// screened reports whether the Life has the check-up on and is old enough for it.
func (l *Life) screened(age int) bool {
	s := l.c.Life.Illness.Screening
	return s.Option != "" && age >= s.MinAge && l.heldOption(s.Group, s.Option)
}

// careEffect is the care the Life gets from the arc's disease now: a modern care that does not exist yet counts as none.
func (l *Life) careEffect(d *content.Disease) *content.Care {
	il := &l.c.Life.Illness
	care := il.CareOf(l.facts[content.FactIllnessCare])
	if care == nil || (care.Modern && l.year < d.CareFrom) {
		care = il.CareOf("none")
	}
	return care
}

// arcDeathChance is the extra yearly chance of dying in the active arc (0 without one).
func (l *Life) arcDeathChance() float64 {
	d := l.activeDisease()
	if d == nil {
		return 0
	}
	il := &l.c.Life.Illness
	// Before its diagnosis card comes (within the disease's delay), the arc does not kill: the player is always told
	// and asked about care first (2026-11-30 playtest: a cancer went from symptoms to death with no card between).
	if l.facts[content.FactIllnessStage] == "symptoms" && l.year-l.illnessSince <= d.DelayYears[1] {
		return 0
	}
	p := d.DeathChance * fmath.Pow(il.Escalate, float64(max(0, l.year-l.illnessSince)))
	if l.facts[content.FactIllnessStage] == "diagnosed" {
		p *= l.careEffect(d).DeathMult
	}
	if _, early := l.facts[content.FactIllnessEarly]; early {
		p *= il.EarlyDeathMult
	}
	return min(p, 0.95)
}

// withArc folds the arc's death chance into the year's death chance.
func (l *Life) withArc(q float64) float64 {
	if p := l.arcDeathChance(); p > 0 {
		return 1 - (1-q)*(1-p)
	}
	return q
}

// riskMult is the all-cause hazard multiplier of the Life's ties, chronic conditions, survivorship and diet.
func (l *Life) riskMult(age int) float64 {
	il := &l.c.Life.Illness
	m := 1.0
	if t := l.c.Life.Modifiers.SocialTies; t != nil && age >= t.FromAge {
		partner := l.hasAlive(content.RoleSpouse) || l.hasAlive(content.RolePartner)
		child := l.hasAlive(content.RoleChild)
		if !partner {
			m *= t.NoPartner
		}
		if !child {
			m *= t.NoChildren
		}
		if !partner && !child {
			m *= t.Alone
		}
		if l.stats.Relations < t.RelationsBelow {
			m *= t.LowRelations
		}
		m = min(m, t.Max)
	}
	for _, c := range il.Chronic {
		if _, known := l.facts[c.ID]; known {
			m *= c.KnownHazard
		} else if l.chronicHidden[c.ID] {
			m *= c.Hazard
		}
	}
	if _, survivor := l.facts[content.FactSurvivor]; survivor {
		m *= il.SurvivorHazard
	}
	return m * l.riskMods()
}

// riskMods is the product of the Life's lifestyle risk modifiers (diet).
func (l *Life) riskMods() float64 {
	m := 1.0
	for _, r := range l.c.Life.Illness.RiskMods {
		if l.heldOption(r.Group, r.Option) {
			m *= r.Mult
		}
	}
	return m
}

// beginArc turns the death draw of cause into an illness arc when a disease plays that cause out at this age,
// sex, Territory and year. It returns the line that opens the arc.
func (l *Life) beginArc(cause string, age int) ([]Entry, bool) {
	il := &l.c.Life.Illness
	if len(il.Diseases) == 0 || l.stats.Health <= 0 {
		return nil, false
	}
	r := l.workRand(l.year, illnessStream)
	for i := range il.Diseases {
		d := &il.Diseases[i]
		if d.From != cause || age < d.MinAge || age > d.MaxAge || !d.InEra(l.terr.ID, l.year) || (d.Sex != "" && d.Sex != l.origin.Sex) {
			continue
		}
		if r.Float64() >= d.Share {
			continue
		}
		early := d.Screenable && l.year >= d.CareFrom && l.screened(age) && r.Float64() < il.Screening.EarlyChance
		delay := 0
		if !early {
			delay = d.DelayYears[0] + r.IntN(d.DelayYears[1]-d.DelayYears[0]+1)
		}
		hook := &content.FactHook{SetValues: map[string]string{content.FactIllness: d.ID, content.FactIllnessStage: "symptoms"}, Clear: []string{content.FactIllnessCare, content.FactIllnessEarly}}
		text, tone := d.Symptoms, "hard"
		if early {
			hook.SetValues[content.FactIllnessStage] = "diagnosed"
			hook.Set = []string{content.FactIllnessEarly}
			hook.Clear = []string{content.FactIllnessCare}
			text, tone = d.Early, "plain"
		}
		l.setFacts(hook)
		l.illnessSince = l.year
		l.plans = append(l.plans, plan{event: d.Diagnosis, year: l.year + delay})
		l.planAssistedOffer(l.year + delay)
		return []Entry{{EventID: "illness_" + d.ID, Text: text, Kind: KindSystem, Tone: tone}}, true
	}
	return nil, false
}

// advanceIllness runs a year of the active arc (health, care cost, remission) and of the chronic conditions
// (onset, being found by a check-up or by chance).
func (l *Life) advanceIllness(age int) []Entry {
	il := &l.c.Life.Illness
	var out []Entry
	if d := l.activeDisease(); d != nil {
		if d.HealthLoss > 0 {
			l.apply(content.StatHealth, -d.HealthLoss)
		}
		if l.facts[content.FactIllnessStage] == "diagnosed" {
			care := l.careEffect(d)
			if cost := care.Cost * il.CostMult(l.terr.ID, l.year) * l.market.medianIncome; cost > 0 {
				l.changeMoney(-cost)
				out = append(out, Entry{EventID: "illness_care", Text: care.Text, MoneyChange: -cost, Kind: KindSystem, Tone: "plain"})
			}
			chance := d.RemissionChance * care.RemissionMult
			if _, early := l.facts[content.FactIllnessEarly]; early {
				chance *= il.EarlyRemissionMult
			}
			if chance > 0 && l.workRand(l.year, illnessStream^1).Float64() < min(chance, 0.95) {
				l.setFacts(&content.FactHook{Set: []string{content.FactSurvivor}, Clear: []string{content.FactIllness, content.FactIllnessStage, content.FactIllnessCare, content.FactIllnessEarly}})
				out = append(out, Entry{EventID: "illness_remission", Text: d.Remission, Kind: KindSystem, Tone: "good"})
			}
		}
	}
	r := l.workRand(l.year, chronicStream)
	for i := range il.Chronic {
		c := &il.Chronic[i]
		u, v := r.Float64(), r.Float64() // two draws per condition, always, so the stream does not depend on the state
		if _, known := l.facts[c.ID]; known || !c.InEra(l.terr.ID, l.year) {
			continue
		}
		if !l.chronicHidden[c.ID] {
			if u < content.ChanceAt(c.Onset, age)*l.riskMods() {
				if l.chronicHidden == nil {
					l.chronicHidden = map[string]bool{}
				}
				l.chronicHidden[c.ID] = true
			}
			continue
		}
		find := c.FindChance
		if l.screened(age) {
			find = il.Screening.FindChance
		}
		if v < find {
			delete(l.chronicHidden, c.ID)
			l.setFacts(&content.FactHook{Set: []string{c.ID}})
			out = append(out, Entry{EventID: "chronic_" + c.ID, Text: c.Found, Kind: KindSystem, Tone: "hard"})
		}
	}
	return out
}
