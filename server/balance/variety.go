package balance

import (
	"math/rand/v2"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// VarietyPeriods are the periods of a bucket as [from, to] birth years (docs/game-design.md, Content).
var VarietyPeriods = [][2]int{{1850, 1900}, {1900, 1945}, {1945, 1975}, {1975, 2000}, {2000, 2025}, {2025, 2075}}

// Variety is the content-variety measure of one bucket (Territory × period): how much of what two
// random Lives of the bucket saw is the same. Design target: under 30% (not asserted yet).
type Variety struct {
	Territory string
	From, To  int
	Lives     int
	// Shared is the average, over random pairs of Lives, of the decision cards both saw divided by
	// the mean number of cards the two saw. 0 = no overlap, 1 = identical.
	Shared float64
}

// MeasureVariety plays livesPerBucket Lives in every Territory × period bucket (default Pursuit, random
// answers, birth year drawn within the period) and measures the overlap of the decision cards they saw.
// Lives are paired off in order, so the result is deterministic for a seed.
func MeasureVariety(c *content.Bundle, livesPerBucket int, seed uint64) ([]Variety, error) {
	open := *c
	w := *c.World
	w.To += endlessWorldYears // as in Simulate: the End of the Three Worlds would only add noise
	open.World = &w
	var out []Variety
	for _, t := range c.World.Territories {
		for _, p := range VarietyPeriods {
			from, to := max(p[0], c.World.From), min(p[1], c.World.To)
			if from > to {
				continue
			}
			seen := make([]map[string]bool, livesPerBucket)
			for i := range seen {
				s := seed + uint64(i)
				year := from + rand.New(rand.NewPCG(s, 0x3c6ef372fe94f82b)).IntN(to-from+1)
				cards, err := playCards(&open, t.ID, year, s)
				if err != nil {
					return nil, err
				}
				seen[i] = cards
			}
			sum, pairs := 0.0, 0
			for i := 0; i+1 < len(seen); i += 2 {
				a, b := seen[i], seen[i+1]
				if len(a)+len(b) == 0 {
					continue
				}
				common := 0
				for id := range a {
					if b[id] {
						common++
					}
				}
				sum += float64(common) / (float64(len(a)+len(b)) / 2)
				pairs++
			}
			v := Variety{Territory: t.ID, From: p[0], To: p[1], Lives: livesPerBucket}
			if pairs > 0 {
				v.Shared = sum / float64(pairs)
			}
			out = append(out, v)
		}
	}
	return out, nil
}

// playCards lives one Life on the default Pursuit, answering at random, and returns the ids of the
// decision cards it was shown.
func playCards(c *content.Bundle, territory string, year int, seed uint64) (map[string]bool, error) {
	pick := rand.New(rand.NewPCG(seed, 0x6a09e667f3bcc909))
	l, err := engine.Start(c, seed, engine.Birth{Year: year, Territory: territory})
	if err != nil {
		return nil, err
	}
	def := c.DefaultPursuit().ID
	seen := map[string]bool{}
	for l.Status() != engine.Dead {
		if l.Status() == engine.Deciding {
			d := l.Pending()
			seen[d.EventID] = true
			if _, err := l.Choose(d.Choices[pick.IntN(len(d.Choices))].ID); err != nil {
				return nil, err
			}
			continue
		}
		at := l.Year()
		if err := l.SetPursuit(at, def, ""); err != nil && l.Year() == at && l.Status() == engine.Running {
			return nil, err
		}
	}
	return seen, nil
}
