package balance

import (
	"math/rand/v2"
	"runtime"
	"strings"
	"sync"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// FutureReport is how the World Line behaves over many Souls: how often each scenario is drawn into a Soul's
// World Line, and how many Souls, played Life after Life by a bot, reach the End of the Three Worlds.
type FutureReport struct {
	WorldLines         int            // World Lines drawn (one per Soul seed, in the first Kalpa)
	Drawn              map[string]int // by scenario id: World Lines that hold it
	Souls              int            // Souls played towards the End
	Lives              int            // Lives those Souls lived
	ReachedEnd         int            // Souls that met the End scene
	MaxLives           int            // the cap on Lives per Soul
	EndByAfter         int            // of those, Souls whose Afterlife met it (the rest met it alive)
	ClosedEarly        int            // Souls that Dissolved or ended before the End
	LifeAnomalies      AnomalyRate
	AfterlifeAnomalies AnomalyRate
}

// AnomalyRate counts encounters across simulated stages of one kind.
type AnomalyRate struct {
	Stages      int
	WithAnomaly int
	Encounters  int
}

// PerStage is the mean number of Anomalies per simulated stage.
func (r AnomalyRate) PerStage() float64 { return rate(r.Encounters, r.Stages) }

func (r *AnomalyRate) add(other AnomalyRate) {
	r.Stages += other.Stages
	r.WithAnomaly += other.WithAnomaly
	r.Encounters += other.Encounters
}

type anomalyTally struct {
	AnomalyRate
	life int
	met  bool
}

func (t *anomalyTally) observe(life int, years []engine.Year) {
	if len(years) == 0 {
		return
	}
	if life != t.life {
		t.life, t.met = life, false
		t.Stages++
	}
	encounters := 0
	for _, year := range years {
		for _, entry := range year.Entries {
			if strings.HasPrefix(entry.EventID, "anomaly_") {
				encounters++
			}
		}
		if d := year.Decision; d != nil && strings.HasPrefix(d.EventID, "anomaly_") {
			encounters++
		}
	}
	t.Encounters += encounters
	if encounters > 0 && !t.met {
		t.met = true
		t.WithAnomaly++
	}
}

// DrawRate is the share of World Lines that hold a scenario.
func (r FutureReport) DrawRate(id string) float64 { return rate(r.Drawn[id], r.WorldLines) }

// EndRate is the share of Souls that reached the End within the cap.
func (r FutureReport) EndRate() float64 { return rate(r.ReachedEnd, r.Souls) }

// FutureSimulate draws `worldLines` World Lines and plays `souls` Souls, each on an account with one
// other Soul. It plays at most maxLives Lives per Soul, answers cards at random and leaves Afterlives
// by their Rebirth Gates to count how many Souls reach the End.
func FutureSimulate(c *content.Bundle, worldLines, souls, maxLives int, seed uint64) (FutureReport, error) {
	r := FutureReport{WorldLines: worldLines, Drawn: map[string]int{}, MaxLives: maxLives}
	for i := range worldLines {
		for _, s := range engine.DrawWorldLine(c, seed+uint64(i), 1) {
			r.Drawn[s.ID]++
		}
	}
	type simulation struct {
		soul futureSoul
		err  error
	}
	res := make([]simulation, souls)
	kin := sampleAccountKin()
	var wg sync.WaitGroup
	workers := runtime.NumCPU()
	for wk := range workers {
		wg.Go(func() {
			for i := wk; i < souls; i += workers {
				res[i].soul, res[i].err = soulToEnd(c, seed+uint64(i), maxLives, kin)
			}
		})
	}
	wg.Wait()
	for _, run := range res {
		if run.err != nil {
			return FutureReport{}, run.err
		}
		x := run.soul
		r.Souls++
		r.LifeAnomalies.add(x.lifeAnomalies.AnomalyRate)
		r.AfterlifeAnomalies.add(x.afterlifeAnomalies.AnomalyRate)
		if x.reached {
			r.ReachedEnd++
			if x.after {
				r.EndByAfter++
			}
		} else {
			r.ClosedEarly++
		}
	}
	r.Lives = r.LifeAnomalies.Stages
	return r, nil
}

type futureSoul struct {
	reached, after                    bool
	lifeAnomalies, afterlifeAnomalies anomalyTally
}

// Play an opening stretch in the Realm so its events have a chance to appear.
const minAfterlifeSampleYears = 12

// soulToEnd plays one Soul until it meets the End scene, closes, or has lived maxLives Lives.
func soulToEnd(c *content.Bundle, seed uint64, maxLives int, kin []engine.Kin) (futureSoul, error) {
	var result futureSoul
	pick := rand.New(rand.NewPCG(seed, 0x3c6ef372fe94f82b))
	year := c.World.From + pick.IntN(c.World.LastBirth-c.World.From+1)
	s, err := engine.StartSoul(c, seed, engine.Birth{Year: year})
	if err != nil {
		return result, err
	}
	for step := 0; step < 20000 && s.Lives() <= maxLives; step++ {
		stage := s.Stage()
		switch stage {
		case engine.StageEnd:
			result.reached, result.after = true, s.Afterlife() != nil
			return result, nil
		case engine.StageDissolved, engine.StageAbiding:
			return result, nil
		case engine.StageJudgment:
			// The live game supplies account kin when the player answers Judgment.
			s.SetKin(kin)
		}
		if d := s.Pending(); d != nil {
			opts := make([]string, 0, len(d.Choices))
			for _, ch := range d.Choices {
				if stage != engine.StageGate || ch.ID != engine.ChoiceStay { // a Life card may name a choice "stay" too
					opts = append(opts, ch.ID)
				}
			}
			ch := opts[pick.IntN(len(opts))]
			if d.EventID == "offer:rebirth" { // reborn once the Afterlife has been sampled long enough (ADR 0022)
				ch = engine.OfferDecline
				if stage == engine.StageAfterlife && s.Afterlife().Year() >= minAfterlifeSampleYears {
					ch = engine.OfferAccept
				}
			}
			if _, err := s.Choose(ch); err != nil {
				return result, err
			}
			continue
		}
		life := s.Lives()
		years := s.Advance()
		switch stage {
		case engine.StageLife:
			result.lifeAnomalies.observe(life, years)
		case engine.StageAfterlife:
			result.afterlifeAnomalies.observe(life, years)
		}
	}
	return result, nil
}
