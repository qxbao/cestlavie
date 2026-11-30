package balance

import (
	"io/fs"
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"sync"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// Load reads the content for a bulk simulation with every Imprint muted (MuteImprints).
func Load(fsys fs.FS) (*content.Bundle, error) {
	c, err := content.Load(fsys)
	if err == nil {
		MuteImprints(c)
	}
	return c, err
}

// MuteImprints takes every effect of the Imprints out of c (ADR 0030, decided with the user 2026-12-01): Imprints are
// meant to swing a Life hard, so the balance gates measure the paths without them. Cards gated on `imprint.<id>` and
// an Imprint's Gate options and Hidden lines still play.
func MuteImprints(c *content.Bundle) {
	for _, im := range c.Afterlife.Imprints {
		im.Start, im.Skills, im.SkillGrowth, im.Yearly, im.CardWeights, im.Gifts = content.Effects{}, nil, nil, nil, nil, nil
		im.Heat, im.Mortality, im.Income, im.Temperament = 0, 0, 0, ""
	}
}

// ImprintReport counts, per Imprint, the Souls that gained it in their first cycle (a Life, its Afterlife and the
// Rebirth Gate): earned in the Life, received in the Afterlife or chosen at the Gate (ADR 0033). It measures how
// hard each Imprint is to get under random play, the evidence for its rarity; nothing asserts on it.
type ImprintReport struct {
	Souls  int
	Gained map[string]int
}

// ImprintSimulate plays `souls` Souls from a random birth to the start of their second Life (or their end), taking a
// random available Pursuit and answering every card, Gate and Offer at random (accepting the first rebirth Offer).
func ImprintSimulate(c *content.Bundle, souls int, seed uint64) (ImprintReport, error) {
	res := make([][]string, souls)
	errs := make([]error, souls)
	var wg sync.WaitGroup
	workers := runtime.NumCPU()
	for wk := range workers {
		wg.Go(func() {
			for i := wk; i < souls; i += workers {
				res[i], errs[i] = imprintSoul(c, seed+uint64(i))
			}
		})
	}
	wg.Wait()
	out := ImprintReport{Gained: map[string]int{}}
	for i, ids := range res {
		if errs[i] != nil {
			return ImprintReport{}, errs[i]
		}
		out.Souls++
		for _, id := range ids {
			out.Gained[id]++
		}
	}
	return out, nil
}

func imprintSoul(c *content.Bundle, seed uint64) ([]string, error) {
	pick := rand.New(rand.NewPCG(seed, 0x510e527fade682d1))
	year := c.World.From + pick.IntN(c.World.LastBirth-c.World.From+1)
	s, err := engine.StartSoul(c, seed, engine.Birth{Year: year})
	if err != nil {
		return nil, err
	}
	chosen := ""
	for s.Stage() == engine.StageLife {
		if d := s.Pending(); d != nil {
			if _, err := s.Choose(d.Choices[pick.IntN(len(d.Choices))].ID); err != nil {
				return nil, err
			}
			continue
		}
		main, _ := s.Life().Pursuit()
		if open := availablePursuits(s.Life()); chosen == "" || !slices.Contains(open, chosen) {
			if len(open) > 0 {
				chosen = open[pick.IntN(len(open))]
			}
		}
		if chosen != "" && chosen != main {
			if err := s.SetPursuit(s.Life().Year(), chosen, ""); err != nil {
				chosen = ""
			}
		}
		s.Advance()
	}
	for rounds := 0; s.Stage() != engine.StageLife && rounds < 2000; rounds++ {
		if s.Stage() == engine.StageJudgment && s.Verdict() != nil && s.Verdict().Dissolution {
			break
		}
		d := s.Pending()
		if d == nil {
			if s.Stage() != engine.StageAfterlife || s.Afterlife().Year() >= MaxAfterlifeYears {
				break
			}
			s.Advance()
			continue
		}
		var ids []string
		for _, ch := range d.Choices {
			if !(s.Stage() == engine.StageGate && ch.ID == engine.ChoiceStay) && ch.ID != engine.ChoiceAbide && !ch.EndsSoul {
				ids = append(ids, ch.ID)
			}
		}
		if len(ids) == 0 {
			break
		}
		id := ids[pick.IntN(len(ids))]
		if strings.HasPrefix(d.EventID, "offer:") {
			id = engine.OfferDecline
			if d.EventID == "offer:rebirth" {
				id = engine.OfferAccept
			}
		}
		if _, err := s.Choose(id); err != nil {
			return nil, err
		}
	}
	var out []string
	for _, h := range s.Imprints() {
		out = append(out, h.ID)
	}
	for _, id := range s.PendingImprints() {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out, nil
}

func availablePursuits(l *engine.Life) []string {
	var out []string
	for _, p := range l.Pursuits() {
		if p.Available {
			out = append(out, p.ID)
		}
	}
	return out
}
