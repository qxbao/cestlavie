package balance

import (
	"math/rand/v2"
	"slices"
	"strings"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// Ventures (ADR 0021): how often a founder who opens a Venture builds one valued at a billion constant dollars. A
// sampled Life is born 1950–2000 in a random Territory and answers cards at random; from 22 it tries each year to
// open a Venture type (with its savings, else a loan) until one opens, then expands whenever it can and takes every
// Funding round. The balance gate holds the billion rate near 1 in 200 Lives that opened a Venture.

// VentureBillion is the valuation, in constant dollars, a Venture must reach to count.
const VentureBillion = 1e9

// VentureReport counts the sampled Lives, those that opened a Venture, and those whose Venture reached a billion;
// Peaks is the highest valuation each opened Venture reached.
type VentureReport struct {
	Lives, Opened, Billion int
	Rounds                 int // Funding rounds taken
	Peaks                  []float64
}

// BillionRate is the share of Lives that opened a Venture and saw it valued at a billion.
func (r VentureReport) BillionRate() float64 { return rate(r.Billion, r.Opened) }

// VentureSimulate plays lives sampled founders.
func VentureSimulate(c *content.Bundle, lives int, seed uint64) (VentureReport, error) {
	res := make([]ventureLife, lives)
	parallel(lives, func(i int) { res[i] = ventureRun(c, seed+uint64(i)) })
	r := VentureReport{Lives: lives}
	for _, l := range res {
		if l.err != nil {
			return r, l.err
		}
		r.Rounds += l.rounds
		if !l.opened {
			continue
		}
		r.Opened++
		r.Peaks = append(r.Peaks, l.peak)
		if l.peak >= VentureBillion {
			r.Billion++
		}
	}
	slices.Sort(r.Peaks)
	return r, nil
}

type ventureLife struct {
	err    error
	opened bool
	peak   float64
	rounds int
}

func ventureRun(c *content.Bundle, seed uint64) ventureLife {
	var out ventureLife
	pick := rand.New(rand.NewPCG(seed, 0x6a09e667f3bcc908))
	birth := engine.Birth{Year: 1950 + pick.IntN(51)}
	l, err := engine.Start(c, seed, birth)
	if err != nil {
		out.err = err
		return out
	}
	var types []string
	for _, b := range c.Investment.Businesses {
		if b.Venture() {
			types = append(types, b.ID)
		}
	}
	answer := func(d *engine.Decision) string {
		switch {
		case d.EventID == "business_round":
			out.rounds++
			return "business_round_accept"
		case d.EventID == content.JobOfferID:
			return content.JobDeclineID
		}
		if strings.HasPrefix(d.Choices[0].ID, "invest:") { // an investment card (how to pay): the first way, not "later"
			return d.Choices[0].ID
		}
		return d.Choices[pick.IntN(len(d.Choices))].ID
	}
	for l.Status() != engine.Dead {
		if d := l.Pending(); d != nil {
			if _, err := l.Choose(answer(d)); err != nil {
				out.err = err
				return out
			}
			continue
		}
		if !out.opened && l.Age() >= 22 {
			for _, id := range types {
				if _, err := l.Choose(engine.BusinessActionID(l.Money().Year, id)); err != nil {
					continue
				}
				for d := l.Pending(); d != nil; d = l.Pending() {
					if _, err := l.Choose(answer(d)); err != nil {
						out.err = err
						return out
					}
				}
				if slices.ContainsFunc(l.Investments().Businesses, func(b engine.BusinessHolding) bool { return b.Venture }) {
					out.opened = true
					break
				}
			}
		}
		for _, b := range l.Investments().Businesses {
			if !b.Venture {
				continue
			}
			out.peak = max(out.peak, b.Valuation)
			for _, a := range b.Actions {
				if a.Verb == "expand" && a.Enabled {
					_, _ = l.Choose(a.ChoiceID)
				}
			}
		}
		main, second := l.Pursuit()
		at := l.Year()
		if err := l.SetPursuit(at, main, second); err != nil && l.Year() == at && l.Status() == engine.Running && l.Pending() == nil {
			out.err = err
			return out
		}
	}
	return out
}
