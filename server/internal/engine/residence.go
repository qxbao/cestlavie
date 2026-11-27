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
	if id == "" || id == l.terr.ID {
		return
	}
	l.departures = append(l.departures, residenceDeparture{territory: l.terr.ID, year: year})
	l.terr = l.c.World.Territory(id)
	l.residenceKind = residenceKind(l.seed, year, l.terr.At(year).UrbanShare)
	l.setMoneyMarket(year)
	l.updateIncomeRank()
	l.transferEmployment(year, entry)
}
