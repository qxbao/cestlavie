package balance

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"sync"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// VarietyPeriods are the periods of a bucket as [from, to] birth years (docs/game-design.md, Content).
var VarietyPeriods = [][2]int{{1850, 1900}, {1900, 1945}, {1945, 1975}, {1975, 2000}, {2000, 2025}, {2025, 2075}}

// Variety is the content-variety measure of one bucket (Territory × period): how much of what two
// random Lives of the bucket saw is the same. Design target: under 30%.
type Variety struct {
	Territory string
	From, To  int
	Lives     int
	// Shared is the average, over random pairs of Lives, of the number of distinct cards both saw
	// divided by the mean number of distinct cards the two saw. 0 = no overlap, 1 = identical.
	Shared float64
	// BriefSightings counts decision and automatic cards from this brief seen in the sampled Lives.
	BriefSightings int
}

// MeasureVariety plays livesPerBucket Lives in every Territory × period bucket with random Pursuit
// preferences, answers and birth years within the period. It measures the overlap of the cards they saw
// through death or the End of the Three Worlds.
// Lives are paired off in order, so the result is deterministic for a seed.
func MeasureVariety(c *content.Bundle, livesPerBucket int, seed uint64) ([]Variety, error) {
	if livesPerBucket < 2 {
		return nil, fmt.Errorf("variety needs at least two Lives per bucket, got %d", livesPerBucket)
	}
	var out []Variety
	for _, t := range c.World.Territories {
		for _, p := range VarietyPeriods {
			from, to := max(p[0], c.World.From), min(p[1], c.World.To)
			if from > to {
				continue
			}
			brief := fmt.Sprintf("%s/%d-%d", t.ID, p[0], p[1])
			v := Variety{Territory: t.ID, From: p[0], To: p[1], Lives: livesPerBucket}
			seen := make([]map[string]bool, livesPerBucket)
			sightings := make([]int, livesPerBucket)
			errs := make([]error, livesPerBucket)
			var wg sync.WaitGroup // every Life is independent, so the bucket plays them on all cores
			workers := runtime.NumCPU()
			for wk := range workers {
				wg.Go(func() {
					for i := wk; i < livesPerBucket; i += workers {
						s := seed + uint64(i)
						year := from + rand.New(rand.NewPCG(s, 0x3c6ef372fe94f82b)).IntN(to-from+1)
						seen[i], sightings[i], errs[i] = playCards(c, t.ID, year, s, brief)
					}
				})
			}
			wg.Wait()
			for i := range seen {
				if errs[i] != nil {
					return nil, errs[i]
				}
				v.BriefSightings += sightings[i]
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
			if pairs > 0 {
				v.Shared = sum / float64(pairs)
			}
			out = append(out, v)
		}
	}
	return out, nil
}

// playCards lives one Life with seeded Pursuit preferences and answers. It checks brief gating
// for every card shown and returns the IDs of decision and automatic cards and the number of sightings
// for the birth brief.
func playCards(c *content.Bundle, territory string, year int, seed uint64, birthBrief string) (map[string]bool, int, error) {
	pick := rand.New(rand.NewPCG(seed, 0x6a09e667f3bcc909))
	l, err := engine.Start(c, seed, engine.Birth{Year: year, Territory: territory})
	if err != nil {
		return nil, 0, err
	}
	// Keep the same preferences for the whole Life and use a separate stream from the answers.
	// Life.Pursuits reports availability in the bundle's Pursuit order.
	preference := rand.New(rand.NewPCG(seed, 0x94d049bb133111eb))
	preferred := preference.Perm(len(c.Pursuits))
	seen := map[string]bool{}
	sightings := 0
	observe := func(id string, year engine.Year) error {
		event := c.Event(id)
		if event == nil {
			return nil // Engine-generated entries such as birth and death are not cards.
		}
		seen[id] = true
		if event.Brief == "" {
			return nil
		}
		if !event.InBucket(year.CardTerritory, year.Year) {
			return fmt.Errorf("card %s from %s appeared in %s in %d (seed %d)", id, event.Brief, year.CardTerritory, year.Year, seed)
		}
		if event.Brief == birthBrief {
			sightings++
		}
		return nil
	}
	for l.Status() != engine.Dead {
		available := l.Pursuits()
		var main, second string
		for _, i := range preferred {
			p := available[i]
			if !p.Available {
				continue
			}
			if main == "" {
				main = p.ID
				continue
			}
			second = p.ID
			break
		}
		if current, other := l.Pursuit(); current != main || other != second {
			// Change the Pursuits between Advances so every simulated year is observed.
			if err := l.SetPursuit(l.Year()-1, main, second); err != nil {
				return nil, 0, err
			}
		}
		for _, year := range l.Advance() {
			for _, e := range year.Entries {
				if err := observe(e.EventID, year); err != nil {
					return nil, 0, err
				}
			}
			if d := year.Decision; d != nil {
				if err := observe(d.EventID, year); err != nil {
					return nil, 0, err
				}
				if _, err := l.Choose(d.Choices[pick.IntN(len(d.Choices))].ID); err != nil {
					return nil, 0, err
				}
			}
		}
	}
	return seen, sightings, nil
}
