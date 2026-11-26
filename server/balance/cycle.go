package balance

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"strings"
	"sync"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// CycleReport is how often the cross-Soul events of an account with a second Soul happen: a Rebirth Gate that
// offers a rebirth into the player's own lineage, and a Life that meets a familiar stranger.
type CycleReport struct {
	Souls          int
	Lives          int // Lives played
	Familiar       int // Lives in which a familiar-Soul Anomaly fired
	Gates          int // chosen Rebirth Gates reached
	LineageOffered int // of those, Gates that offered the rebirth into one's own lineage
	Heirs          int // Souls with a living descendant when they reached the Gate
}

// LineageRate is the share of chosen Gates that offered the lineage.
func (r CycleReport) LineageRate() float64 { return rate(r.LineageOffered, r.Gates) }

// FamiliarRate is the share of Lives with a familiar-Soul Anomaly.
func (r CycleReport) FamiliarRate() float64 { return rate(r.Familiar, r.Lives) }

func rate(n, of int) float64 {
	if of == 0 {
		return 0
	}
	return float64(n) / float64(of)
}

func sampleAccountKin() []engine.Kin {
	return []engine.Kin{{Soul: "other", Territory: "vietnam_south", Year: 1990, Living: 3}}
}

// CycleSimulate plays `souls` Souls that each have one other Soul on the account (a living lineage in
// Vietnam), from birth to their first chosen Rebirth Gate, answering every card at random.
func CycleSimulate(c *content.Bundle, souls int, seed uint64) (CycleReport, error) {
	kin := sampleAccountKin()
	res := make([]CycleReport, souls)
	errs := make([]error, souls)
	var wg sync.WaitGroup
	workers := runtime.NumCPU()
	for wk := range workers {
		wg.Go(func() {
			for i := wk; i < souls; i += workers {
				res[i], errs[i] = cycleSoul(c, seed+uint64(i), kin)
			}
		})
	}
	wg.Wait()
	var out CycleReport
	for i, r := range res {
		if errs[i] != nil {
			return CycleReport{}, errs[i]
		}
		out.Souls++
		out.Lives += r.Lives
		out.Familiar += r.Familiar
		out.Gates += r.Gates
		out.LineageOffered += r.LineageOffered
		out.Heirs += r.Heirs
	}
	return out, nil
}

func cycleSoul(c *content.Bundle, seed uint64, kin []engine.Kin) (CycleReport, error) {
	var r CycleReport
	pick := rand.New(rand.NewPCG(seed, 0x3c6ef372fe94f82b))
	year := c.World.From + pick.IntN(c.World.To-c.World.From+1)
	s, err := engine.StartSoul(c, seed, engine.Birth{Year: year})
	if err != nil {
		return r, err
	}
	s.SetKin(kin)
	r.Lives = 1
	met := false // a Life counts once however many familiar strangers it meets
	for s.Stage() == engine.StageLife {
		if d := s.Pending(); d != nil {
			if strings.HasPrefix(d.EventID, "anomaly_familiar") && !met {
				met = true
				r.Familiar++
			}
			if _, err := s.Choose(d.Choices[pick.IntN(len(d.Choices))].ID); err != nil {
				return r, err
			}
			continue
		}
		main := c.DefaultPursuit().ID
		for _, p := range s.Life().Pursuits() {
			if p.ID == "family" && p.Available {
				main = p.ID
			}
		}
		at, stage := s.Life().Year(), s.Stage()
		if err := s.SetPursuit(at, main, ""); err != nil && s.Life().Year() == at && s.Stage() == stage {
			return r, err
		}
	}
	if s.Stage() != engine.StageJudgment || s.Verdict().Dissolution {
		return r, nil
	}
	if _, err := s.Choose(engine.ChoiceContinue); err != nil {
		return r, err
	}
	for rounds := 0; s.Stage() == engine.StageAfterlife && rounds < 400; rounds++ {
		if d := s.Pending(); d != nil {
			if _, err := s.Choose(d.Choices[pick.IntN(len(d.Choices))].ID); err != nil {
				return r, err
			}
			continue
		}
		a := s.Afterlife()
		gate := ""
		for _, p := range a.Pursuits() {
			if def := a.Realm().Pursuit(p.ID); p.Available && def != nil && def.Gate {
				gate = p.ID
			}
		}
		if gate == "" { // a Realm the bot cannot leave by itself: this Soul is not measured
			return r, nil
		}
		if a.Year() >= MaxAfterlifeYears {
			return r, fmt.Errorf("seed %d: no Rebirth Gate within %d Afterlife years", seed, MaxAfterlifeYears)
		}
		heirs := a.Heirs()
		at, stage := a.Year()+1, s.Stage()
		if err := s.SetPursuit(at, gate, ""); err != nil && s.Stage() == stage && s.Afterlife().Year() < at {
			return r, err
		}
		if g := s.Gate(); g != nil && !g.Forced {
			r.Gates++
			if heirs > 0 {
				r.Heirs++
			}
			for _, o := range g.Options {
				if o.ID == content.LineageGateID {
					r.LineageOffered++
				}
			}
		}
	}
	return r, nil
}
