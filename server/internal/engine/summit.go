package engine

import "cestlavie/server/content"

// Summits (ADR 0033): the heights a Life has reached at least once, kept when it later falls from them, so an
// Imprint's `earn` can read a career that peaked long before the Life ended. Keys: `politics` and `army` (the top
// rung of that Office track), `coup` (an Office seized by a Coup), `billion` (a Venture valued at a billion constant
// dollars) and an Occupation id (its top rank).

// summitBillion is the valuation, in constant dollars, of a billion-dollar Venture (balance.VentureBillion).
const summitBillion = 1e9

// noteSummits records the heights the Life stands on now. It only adds, so calling it more than once is harmless.
func (l *Life) noteSummits() {
	mark := func(k string) {
		if l.summits == nil {
			l.summits = map[string]bool{}
		}
		l.summits[k] = true
	}
	if o := &l.office; o.held() {
		if o.rank == len(o.row.Track(o.track))-1 {
			mark(o.track)
		}
		if o.way == content.WayCoup {
			mark(content.WayCoup)
		}
	}
	if job := l.work.job; job != nil && l.work.rank == len(job.Ranks)-1 {
		mark(job.ID)
	}
	for _, b := range l.investment.businesses {
		if b.Venture && b.Valuation >= summitBillion {
			mark("billion")
		}
	}
}

// summitEnv is the `summit` map the conditions read (a key never reached reads false).
func (l *Life) summitEnv() map[string]bool {
	l.noteSummits()
	return l.summits
}
