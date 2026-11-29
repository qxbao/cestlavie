package engine

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"cestlavie/server/content"
	"cestlavie/server/internal/fmath"
)

// Birth selects where and when a Life is born. A zero field means "draw it".
type Birth struct {
	Year      int    // calendar year within the World range
	Territory string // Territory id
	Country   string // Country id: with no Territory, the Territory is drawn among the Country's by real births
	Name      string // optional display name of the Life being started
}

// Origin is where, when and into what a Life was born.
type Origin struct {
	Year        int    `json:"year"`
	Territory   string `json:"territory"`
	Polity      string `json:"polity"`
	Standing    string `json:"standing"`
	Sex         string `json:"sex"`
	Faith       string `json:"faith"`
	Branch      string `json:"branch,omitempty"` // the denomination within the Faith, if the Territory has any
	IncomeFifth int    `json:"income_fifth"`     // 1 = poorest … 5 = richest
}

const fifths = 5

func drawSex(rng *rand.Rand, maleShare float64) string {
	if rng.Float64() < maleShare {
		return "male"
	}
	return "female"
}

// namingBackground draws a Figure's Faith and Birth Standing in its own birth cohort.
// A known household supplies its Faith and Standing wherever the cohort supports them.
func namingBackground(rng *rand.Rand, ty *content.TerritoryYear, faith, standing string) (string, string) {
	if i := slices.Index(content.FaithIDs, faith); i < 0 || ty.Faith[i] == 0 {
		faith = content.FaithIDs[pick(ty.Faith, rng.Float64())]
	}
	if i := slices.Index(content.StandingIDs, standing); i < 0 || ty.Standing[i] == 0 {
		standing = content.StandingIDs[pick(ty.Standing, rng.Float64())]
	}
	return faith, standing
}

// inherit gives a Life born into a known household its father's Faith and Birth Standing wherever
// the Territory-year supports them. It runs after draw, so the random draws keep their order.
func (o *Origin) inherit(t *content.Territory, father BirthParent) {
	ty := t.At(o.Year)
	if i := slices.Index(content.FaithIDs, father.Faith); i >= 0 && ty.Faith[i] > 0 && father.Faith != o.Faith {
		o.Faith, o.Branch = father.Faith, t.MainBranch(father.Faith)
	}
	if i := slices.Index(content.StandingIDs, father.Standing); i >= 0 && ty.Standing[i] > 0 {
		o.Standing = father.Standing
	}
}

// randomBirthRoom is how many years a randomly drawn birth leaves before the end of the timeline.
const randomBirthRoom = 50

// draw resolves the birth of a Life. The random draws are always consumed in the same order,
// so a Life born with an override replays identically when it is later rebuilt from the
// resolved (year, Territory) alone.
func draw(c *content.Bundle, rng *rand.Rand, b Birth) (Origin, *content.Territory, float64, error) {
	w := c.World
	// An undrawn year leaves room for a Life before the timeline ends: a random birth in 2060 lived 15 years and
	// died at the End of the Three Worlds. A later year is still open to a chosen birth (the "future" era).
	last := max(w.From, w.To-randomBirthRoom)
	yearDraw := w.From + rng.IntN(last-w.From+1)
	terrDraw, standingDraw, faithDraw, fifthDraw := rng.Float64(), rng.Float64(), rng.Float64(), rng.Float64()

	year := yearDraw
	if b.Year != 0 {
		if b.Year < w.From || b.Year > w.To {
			return Origin{}, nil, 0, fmt.Errorf("birth year %d is outside %d–%d", b.Year, w.From, w.To)
		}
		year = b.Year
	}

	if b.Country != "" && !w.HasCountry(b.Country) {
		return Origin{}, nil, 0, fmt.Errorf("unknown country %q", b.Country)
	}
	t := w.Territory(b.Territory)
	switch {
	case b.Territory != "" && t == nil:
		return Origin{}, nil, 0, fmt.Errorf("unknown Territory %q", b.Territory)
	case t == nil:
		pool := w.Territories
		if b.Country != "" {
			pool = slices.DeleteFunc(slices.Clone(pool), func(c *content.Territory) bool { return c.Country != b.Country })
		}
		if len(pool) == 0 {
			return Origin{}, nil, 0, fmt.Errorf("country %q has no Territory", b.Country)
		}
		var total float64
		for _, c := range pool {
			total += c.At(year).Births
		}
		r := terrDraw * total
		t = pool[len(pool)-1]
		for _, c := range pool {
			if r < c.At(year).Births {
				t = c
				break
			}
			r -= c.At(year).Births
		}
	}

	ty := t.At(year)
	fi := pick(ty.Faith, faithDraw)
	o := Origin{
		Year: year, Territory: t.ID, Polity: t.PolityAt(year).ID,
		Standing:    content.StandingIDs[pick(ty.Standing, standingDraw)],
		Faith:       content.FaithIDs[fi],
		Branch:      t.BranchAt(content.FaithIDs[fi], within(ty.Faith, fi, faithDraw)),
		IncomeFifth: 1 + min(int(fifthDraw*fifths), fifths-1),
	}
	return o, t, hazardModifier(c.Life.Modifiers, ty, o), nil
}

// pick draws an index from shares by a uniform number in [0,1).
func pick(shares []float64, u float64) int {
	var total float64
	for _, s := range shares {
		total += s
	}
	r := u * total
	for i, s := range shares {
		if r < s {
			return i
		}
		r -= s
	}
	return len(shares) - 1
}

// hazardModifier is the relative death hazard of an individual against its Territory–year, from
// Birth Standing and income fifth. Both factors are normalised over the Territory–year's
// distribution so that the population-wide mortality stays that of the table.
func hazardModifier(m content.MortalityModifiers, ty *content.TerritoryYear, o Origin) float64 {
	// Standing.
	var mean float64
	for i, id := range content.StandingIDs {
		mean += ty.Standing[i] * m.Standing[id]
	}
	standing := m.Standing[o.Standing] / mean

	// Income fifth: shares of income from a Lorenz curve L(p)=p^a whose Gini is the table's.
	a := (1 + ty.Gini) / (1 - ty.Gini)
	w := make([]float64, fifths)
	var wMean float64
	for k := range w {
		share := fmath.Pow(float64(k+1)/fifths, a) - fmath.Pow(float64(k)/fifths, a)
		w[k] = fmath.Pow(share*fifths, -m.IncomeExponent)
		wMean += w[k] / fifths
	}
	return standing * w[o.IncomeFifth-1] / wMean
}

// within is where u falls inside the share of the picked index, in [0,1): the rest of a draw that picked
// a Faith decides its branch, so a denomination costs no extra random number.
func within(shares []float64, picked int, u float64) float64 {
	var total, before float64
	for i, s := range shares {
		total += s
		if i < picked {
			before += s
		}
	}
	if shares[picked] <= 0 {
		return 0
	}
	return min(max((u*total-before)/shares[picked], 0), 1-1e-12)
}
