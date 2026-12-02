package engine

import "cestlavie/server/content"

// setContextEnv fills the values every condition may read that are not plain state: the Temperament, the Focus
// in force, the years since each fact was set (`fact_age`), and this year's economy for the Life (`recession`,
// `state_jobs`, `work_years`). Cards, choices, odds, Moments, the stat adaptation and the job search all read the
// same values.
func (l *Life) setContextEnv(env *content.Env, year int) {
	env.Temperament = l.identity.Temperament
	if !l.resolvingFocus {
		if f := l.activeFocus(year); f != nil {
			env.Focus = f.ID
		}
	}
	env.FactAge = make(map[string]int, len(l.factYear))
	for id, set := range l.factYear {
		env.FactAge[id] = year - set
	}
	env.Recession = l.recession()
	l.setDisasterEnv(env, year)
	env.Karma = l.karmaEnv()
	l.setWorldEnv(env, year)
	env.StateJobs = l.c.Investment.PrivateBanned(l.terr.ID, year)
	l.setOfficeEnv(env, year)
	env.Summit = l.summitEnv()
	env.InsuredYears, env.PeakWealth = l.insuredYears, l.peakWealth
	env.IncomeFifth = l.origin.IncomeFifth
	env.WorkYears = 0
	for _, o := range l.c.Occupations {
		env.WorkYears += l.investment.tradeYears[o.ID]
	}
}

// adaptStats is hedonic adaptation (ADR 0013): at the start of each year, Happiness and Relations drift toward
// a baseline, so good things fade and hard things linger instead of pinning a stat at 80–100 or 0–20.
//
//	baseline = clamp(base + sum of the deltas of every shift whose `when` holds, 0..100)
//	above:   v -= round((v - baseline) * gain_fade)       (a gain is about half gone in a year)
//	below:   v += round((baseline - v) * loss_recovery)   (a loss heals more slowly)
//
// The baseline reads lasting state only (Temperament, the Focus in force, living with a partner or alone,
// Life facts such as widowed or divorced and how long ago they were set), never this year's events, so where
// the player puts their Focus moves the level the stats return to. The drift runs before the year's events and
// writes no ledger line: the stat bars just move, and ledger tone still follows the events' own effects.
// Deterministic, no RNG. The numbers are all content (life.yml `adaptation`).
func (l *Life) adaptStats() {
	a := l.c.Life.Adaptation
	if a == nil || len(a.Stats) == 0 {
		return
	}
	env := l.env()
	for _, stat := range content.AdaptedStats { // fixed order, though the stats do not read each other
		s := a.Stats[stat]
		if s == nil {
			continue
		}
		if p := l.stats.ptr(stat); p != nil {
			*p = clampStat(stat, s.Drift(*p, s.BaselineIn(env)))
		}
	}
}
