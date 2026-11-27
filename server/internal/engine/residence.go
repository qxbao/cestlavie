package engine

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
