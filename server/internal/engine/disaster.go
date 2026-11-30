package engine

import "cestlavie/server/content"

// Hard years (ADR 0027, content/disasters.yml). Each year the Life's Territory of residence may have a sourced
// disaster (a famine, an earthquake, a great flood) or, failing one, a bad season drawn from the Territory's hazard
// table. It cuts the year's income of a farming household by the kind's share (a smaller share, often none, in
// town), writes one ledger line and is read by every card as `disaster`, `disaster_event` and `disaster_hit`.

// disasterStream is the yearly draw of the bad season, apart from every other stream: it is drawn every year, so a
// sourced disaster or a new hazard row never moves another draw.
const disasterStream = 0x3c6ef372fe94f82b

// farming reports whether the Life's household lives off the land this year: in the countryside, with a farm job,
// or with no job, pension or Office of its own (a child or an adult working the family plot).
func (l *Life) farming() bool {
	if l.residenceKind != "rural" {
		return false
	}
	if job := l.work.job; job != nil {
		return job.Sector == "agriculture"
	}
	return !l.work.retired && !l.office.held()
}

// openDisaster finds the year's hard year where the Life lives and cuts the year's income; openMoneyYear calls it
// once the income is set, so the shared purse and the household take the cut too.
func (l *Life) openDisaster() {
	l.disaster, l.disasterHit, l.disasterYear = nil, false, l.year
	book := l.c.Disasters
	if book == nil {
		return
	}
	u := l.workRand(l.year, disasterStream).Float64()
	d := book.Historic(l.terr.ID, l.year)
	if d == nil {
		d = book.Season(l.terr.ID, l.year, u)
	}
	if d == nil {
		return
	}
	l.disaster = d
	loss := d.TownLoss
	if l.farming() {
		loss = d.FarmLoss
	}
	if loss > 0 && l.money.YearlyIncome > 0 {
		l.money.YearlyIncome *= 1 - loss
		l.disasterHit = true
	}
}

// disasterEntry is the year's ledger line of its hard year: the sourced disaster's own line, else the kind's line for
// a farming household or, when town life is hit too, for everyone else. A bad season that spares the town writes no
// line in town.
func (l *Life) disasterEntry() (Entry, bool) {
	d := l.disaster
	if d == nil || l.disasterYear != l.year {
		return Entry{}, false
	}
	k := l.c.Disasters.Kinds[d.Kind]
	text := d.Text
	switch {
	case text != "":
	case l.farming():
		text = k.FarmText
	case k.TownLoss > 0:
		text = k.TownText
	default:
		return Entry{}, false
	}
	e := Entry{EventID: "disaster_" + d.Kind, Text: text, Kind: "system", Tone: "hard"}
	if d.Event != "" {
		e.Title = d.Name
	}
	return e, true
}

// setDisasterEnv fills `disaster`, `disaster_event` and `disaster_hit` for the year the hard year was found in.
func (l *Life) setDisasterEnv(env *content.Env, year int) {
	if d := l.disaster; d != nil && year == l.disasterYear {
		env.Disaster, env.DisasterEvent, env.DisasterHit = d.Kind, d.Event, l.disasterHit
	}
}
