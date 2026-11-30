package engine

// The material world of a Life's home (ADR 0013, decision 5). The Territory-year says what share of households
// have electricity, a bank account and each appliance (content/material.yml); the Life draws once per home
// (at birth, and again on every move) one number per item, and a home has an item in a year when its number is
// below that year's share. The draws come from their own stream and never move with the year, so the same home
// gains an item exactly when adoption passes its number, and a Life replays identically.

const homeStream = 31 // the salt of the home draws, apart from every other stream

// homeItems fixes the order of the draws.
const (
	homeElectricity = iota
	homeTV
	homeFridge
	homeComputer
	homeLandline
	homeMobile
	homeInternet
	homeBank
	homeItemCount
)

// homeCache is the home of one year; it is rebuilt when the year, the place, the work or the home itself changes.
type homeCache struct {
	valid   bool
	year    int
	terr    string
	kind    string
	epoch   int
	formal  bool
	owner   bool
	has     map[string]bool
	bank    bool
	stock   bool
	housing bool
}

// newHome starts a new home: the next draws of the stream replace the old ones.
func (l *Life) newHome() { l.homeEpoch++ }

// homeDraws returns the Life's numbers for the current home.
func (l *Life) homeDraws() [homeItemCount]float64 {
	var u [homeItemCount]float64
	rng := newRand(mix(l.seed, l.homeEpoch, homeStream))
	for i := range u {
		u[i] = rng.Float64()
	}
	return u
}

// richBanks is the Wealth from which a Life keeps a bank account wherever the Territory-year has banks.
const richBanks = 70

// homeFor returns what the home has in a year: its items, whether the Life has a bank account, and the
// Territory-year's stock exchange and state housing.
func (l *Life) homeFor(year int) *homeCache {
	formal := l.work.job != nil && l.work.job.Sector != "agriculture"
	// A business owner or a rich Life banks wherever banks exist (2026-11-30 playtest: the owner of two companies had
	// no account, so no bonds, funds or shares, and nothing said why).
	owner := len(l.investment.businesses) > 0 || l.stats.Wealth >= richBanks
	h := &l.home
	if h.valid && h.year == year && h.terr == l.terr.ID && h.kind == l.residenceKind && h.epoch == l.homeEpoch && h.formal == formal && h.owner == owner {
		return h
	}
	m := l.terr.MaterialAt(year)
	urban := l.terr.At(year).UrbanShare
	national := m.ElectricityUrban*urban + m.ElectricityRural*(1-urban)
	here := m.ElectricityRural
	if l.residenceKind == "urban" {
		here = m.ElectricityUrban
	}
	u := l.homeDraws()
	has := map[string]bool{"electricity": u[homeElectricity] < here}
	// An appliance needs power: among the households with electricity, the item is as common as it is nationally
	// among households with it.
	owns := func(i int, share float64) bool {
		return has["electricity"] && national > 0 && u[i] < share/national
	}
	has["tv"] = owns(homeTV, m.TV)
	has["fridge"] = owns(homeFridge, m.Fridge)
	has["computer"] = owns(homeComputer, m.Computer)
	has["landline"] = owns(homeLandline, m.Landline)
	has["mobile"] = owns(homeMobile, m.Mobile)
	has["internet"] = owns(homeInternet, m.Internet)
	has["phone"] = has["landline"] || has["mobile"]
	has["video_call"] = has["internet"] && (has["mobile"] || has["computer"])
	// A bank account follows electrification (town households have one more often), and wages paid outside
	// farming open one earlier.
	bank := m.Bank
	if national > 0 {
		bank *= here / national
	}
	if formal {
		bank *= l.c.World.Material.FormalPayBankFactor
	}
	*h = homeCache{valid: true, year: year, terr: l.terr.ID, kind: l.residenceKind, epoch: l.homeEpoch, formal: formal, owner: owner,
		has: has, bank: u[homeBank] < bank || owner && m.Bank > 0, stock: m.StockExchange, housing: m.StateHousing}
	return h
}

// HomeHas reports what the Life's home has now (the keys of the `home_has` condition variable).
func (l *Life) HomeHas() map[string]bool { return l.homeFor(l.year).has }

// homeItemOrder is the order HomeItems lists a home's items in (the derived phone and video_call are left out).
var homeItemOrder = []string{"electricity", "tv", "fridge", "computer", "landline", "mobile", "internet"}

// HomeItems lists what the Life's home has now: the items of homeItemOrder it has, then "bank" for an account.
func (l *Life) HomeItems() []string {
	h := l.homeFor(l.year)
	var out []string
	for _, id := range homeItemOrder {
		if h.has[id] {
			out = append(out, id)
		}
	}
	if h.bank {
		out = append(out, "bank")
	}
	return out
}
