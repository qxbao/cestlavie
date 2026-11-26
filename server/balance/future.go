package balance

import (
	"math/rand/v2"
	"runtime"
	"sync"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// FutureReport is how the World Line behaves over many Souls: how often each scenario is drawn into a Soul's
// World Line, and how many Souls, played Life after Life by a bot, reach the End of the Three Worlds.
type FutureReport struct {
	WorldLines  int            // World Lines drawn (one per Soul seed, in the first Kalpa)
	Drawn       map[string]int // by scenario id: World Lines that hold it
	Souls       int            // Souls played towards the End
	Lives       int            // Lives those Souls lived
	ReachedEnd  int            // Souls that met the End scene
	MaxLives    int            // the cap on Lives per Soul
	EndByAfter  int            // of those, Souls whose Afterlife met it (the rest met it alive)
	ClosedEarly int            // Souls that Dissolved or ended before the End
}

// DrawRate is the share of World Lines that hold a scenario.
func (r FutureReport) DrawRate(id string) float64 { return rate(r.Drawn[id], r.WorldLines) }

// EndRate is the share of Souls that reached the End within the cap.
func (r FutureReport) EndRate() float64 { return rate(r.ReachedEnd, r.Souls) }

// FutureSimulate draws `worldLines` World Lines and plays `souls` Souls (at most maxLives Lives each, every card
// answered at random, every Afterlife left by its Rebirth Gate) to count how many reach the End.
func FutureSimulate(c *content.Bundle, worldLines, souls, maxLives int, seed uint64) (FutureReport, error) {
	r := FutureReport{WorldLines: worldLines, Drawn: map[string]int{}, MaxLives: maxLives}
	for i := range worldLines {
		for _, s := range engine.DrawWorldLine(c, seed+uint64(i), 1) {
			r.Drawn[s.ID]++
		}
	}
	type result struct {
		lives          int
		reached, after bool
		err            error
	}
	res := make([]result, souls)
	var wg sync.WaitGroup
	workers := runtime.NumCPU()
	for wk := range workers {
		wg.Go(func() {
			for i := wk; i < souls; i += workers {
				res[i].lives, res[i].reached, res[i].after, res[i].err = soulToEnd(c, seed+uint64(i), maxLives)
			}
		})
	}
	wg.Wait()
	for _, x := range res {
		if x.err != nil {
			return FutureReport{}, x.err
		}
		r.Souls++
		r.Lives += x.lives
		if x.reached {
			r.ReachedEnd++
			if x.after {
				r.EndByAfter++
			}
		} else {
			r.ClosedEarly++
		}
	}
	return r, nil
}

// soulToEnd plays one Soul until it meets the End scene, closes, or has lived maxLives Lives.
func soulToEnd(c *content.Bundle, seed uint64, maxLives int) (lives int, reached, byAfterlife bool, err error) {
	pick := rand.New(rand.NewPCG(seed, 0x3c6ef372fe94f82b))
	year := c.World.From + pick.IntN(c.World.To-c.World.From+1)
	s, err := engine.StartSoul(c, seed, engine.Birth{Year: year})
	if err != nil {
		return 0, false, false, err
	}
	for step := 0; step < 20000 && s.Lives() <= maxLives; step++ {
		switch s.Stage() {
		case engine.StageEnd:
			return s.Lives(), true, s.Afterlife() != nil, nil
		case engine.StageDissolved, engine.StageAbiding:
			return s.Lives(), false, false, nil
		}
		if d := s.Pending(); d != nil {
			opts := make([]string, 0, len(d.Choices))
			for _, ch := range d.Choices {
				if ch.ID != engine.ChoiceStay {
					opts = append(opts, ch.ID)
				}
			}
			if _, err := s.Choose(opts[pick.IntN(len(opts))]); err != nil {
				return s.Lives(), false, false, err
			}
			continue
		}
		if s.Stage() != engine.StageAfterlife {
			s.Advance()
			continue
		}
		a := s.Afterlife()
		gate := ""
		for _, p := range a.Pursuits() {
			if def := a.Realm().Pursuit(p.ID); p.Available && def != nil && def.Gate {
				gate = p.ID
			}
		}
		if gate == "" { // a Realm the bot cannot leave by itself: this Soul is not measured further
			return s.Lives(), false, false, nil
		}
		at, stage := a.Year()+1, s.Stage()
		if err := s.SetPursuit(at, gate, ""); err != nil && s.Stage() == stage && s.Afterlife().Year() < at {
			return s.Lives(), false, false, err
		}
	}
	return s.Lives(), false, false, nil
}
