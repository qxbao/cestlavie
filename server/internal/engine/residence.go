package engine

import (
	"slices"

	"cestlavie/server/content"
)

// Residence is where a Life lives in the mortal world.
type Residence struct {
	Territory     string `json:"territory"`
	TerritoryName string `json:"territory_name"`
	Kind          string `json:"kind"`
}

type residenceDeparture struct {
	territory string
	year      int
}

// Residence reports the Life's current Territory and whether it lives in town or country.
func (l *Life) Residence() Residence {
	return Residence{Territory: l.terr.ID, TerritoryName: l.terr.NameAt(l.year), Kind: l.residenceKind}
}

// NewHistoryNotes reports the notes first eligible at this Residence and year in the Life's feed.
// Brief periods are inclusive, so a currently eligible note is old if it also covered the last
// earlier year in which the Life occupied this Territory.
func (l *Life) NewHistoryNotes(r Residence, year int) []content.HistoryNote {
	notes := l.c.HistoryNotes(r.Territory, year)
	if len(notes) == 0 {
		return nil
	}
	start, last := l.birthYear, l.birthYear-1
	for _, departure := range l.departures {
		end := min(departure.year, year-1)
		if departure.territory == r.Territory && end >= start {
			last = end
		}
		start = departure.year
	}
	if l.terr.ID == r.Territory && year > start {
		last = year - 1
	}
	if last < l.birthYear {
		return notes
	}
	previous := l.c.HistoryNotes(r.Territory, last)
	var fresh []content.HistoryNote
	for _, note := range notes {
		if !slices.ContainsFunc(previous, func(old content.HistoryNote) bool { return old.ID == note.ID }) {
			fresh = append(fresh, note)
		}
	}
	return fresh
}

func residenceKind(seed uint64, year int, urbanShare float64) string {
	// Residence has its own draw so creating it preserves the Life's card and outcome rolls.
	if newRand(mix(seed, year, 17)).Float64() < urbanShare {
		return "urban"
	}
	return "rural"
}

func (l *Life) moveTo(id string, year int, entry *Entry) {
	if id == content.MoveToOrigin {
		id = l.origin.Territory
	}
	if id == "" || id == l.terr.ID {
		return
	}
	l.departures = append(l.departures, residenceDeparture{territory: l.terr.ID, year: year})
	if l.homesickBand != 0 { // the band belongs to the place left; next year's score starts afresh
		l.homesickBand = 0
		l.factsDirty = true
	}
	l.sellBusinessesLeftBehind(entry)
	l.terr = l.c.World.Territory(id)
	l.residenceKind = residenceKind(l.seed, year, l.terr.At(year).UrbanShare)
	l.kindChosen = false
	l.newHome()
	l.setMoneyMarket(year)
	l.updateIncomeRank()
	l.transferEmployment(year, entry)
	l.refreshAway()
}

// yearsHere counts the years since the Life arrived in its current Territory (its age if it never moved).
func (l *Life) yearsHere(year int) int {
	since := l.birthYear
	if n := len(l.departures); n > 0 {
		since = l.departures[n-1].year
	}
	return max(0, year-since)
}

// sectorLean scales the weight of each sector in the job offers of a Life that moved to town or country: the
// Territory's employment shares describe the whole Territory, so a Life in town meets fewer farm jobs and a
// Life in the country fewer office and factory jobs.
func sectorLean(kind string, chosen bool) [3]float64 {
	if !chosen {
		return [3]float64{1, 1, 1}
	}
	if kind == "urban" {
		return [3]float64{0.35, 1.1, 1.1}
	}
	return [3]float64{1.25, 0.8, 0.8}
}

// moveWithin changes between town and country in the Life's own Territory. A job that does not exist in the new
// surroundings (farm work in town, a salaried job in the village) is lost, and new offers follow the new setting.
func (l *Life) moveWithin(kind string, entry *Entry) {
	if kind == "" || kind == l.residenceKind {
		return
	}
	l.residenceKind, l.kindChosen = kind, true
	l.newHome()
	if job := l.work.job; job != nil && (kind == "urban") == (job.Sector == "agriculture") {
		l.work = employment{offers: l.work.offers}
		if kind == "urban" {
			entry.Text += " Ở thành phố bạn không còn đất để làm công việc cũ."
		} else {
			entry.Text += " Ở quê không có chỗ cho công việc cũ của bạn."
		}
	}
	l.updateIncomeRank()
}
