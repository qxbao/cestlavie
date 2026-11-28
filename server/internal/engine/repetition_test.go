package engine_test

import (
	"testing"

	"cestlavie/server/internal/engine"
)

// Small cards are capped per Life by life.yml `repetition.small.cap`, however long the Life.
func TestSmallCardsStopAtTheCap(t *testing.T) {
	c := loadSample(t)
	limit := c.Life.Repetition.Small.Cap
	drawn := 0
	for seed := uint64(1); seed <= 12; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{Year: 1960, Territory: "vietnam_north"})
		if err != nil {
			t.Fatal(err)
		}
		p := &played{}
		p.live(t, l, 90)
		n := 0
		for _, d := range p.cards {
			if e := c.Event(d.EventID); e != nil && e.Small {
				n++
			}
		}
		if n > limit {
			t.Fatalf("seed %d drew %d small cards, the cap is %d", seed, n, limit)
		}
		drawn += n
	}
	if drawn == 0 {
		t.Fatal("no small card was drawn at all: the check proves nothing")
	}
}

// A Soul's later Life draws the Moments it already met less often than a Soul that forgot them would.
func TestSecondLifeDrawsSeenMomentsLess(t *testing.T) {
	overlap := func(weight float64) (shared, total int) {
		for seed := uint64(1); seed <= 3; seed++ {
			c := loadSample(t)
			c.Life.Repetition.SeenWeight = weight
			d, _ := playChain(t, c, seed, engine.Birth{Year: 1960, Territory: "vietnam_north"})
			first := map[string]bool{}
			split := -1
			for i, seg := range d.segs {
				if seg.Stage != string(engine.StageLife) && split < 0 {
					split = i
				}
				if split < 0 {
					for _, y := range seg.Years {
						for _, e := range y.Entries {
							if e.Kind == engine.KindMoment {
								first[e.EventID] = true
							}
						}
					}
				}
			}
			from := len(d.segs) - 1 // the first stretch of the second Life
			d.until(engine.StageJudgment)
			for _, seg := range d.segs[from:] {
				for _, y := range seg.Years {
					for _, e := range y.Entries {
						if e.Kind == engine.KindMoment {
							total++
							if first[e.EventID] {
								shared++
							}
						}
					}
				}
			}
		}
		return shared, total
	}
	sharedLow, totalLow := overlap(0.1)
	sharedFull, totalFull := overlap(1)
	if totalLow == 0 || totalFull == 0 {
		t.Fatal("the second Life drew no Moment")
	}
	if low, full := float64(sharedLow)/float64(totalLow), float64(sharedFull)/float64(totalFull); low >= full {
		t.Fatalf("seen Moments were %.2f of the second Life's with a low seen weight, %.2f without one", low, full)
	}
}
