package balance

import (
	"math/rand/v2"
	"runtime"
	"sync"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// ledgerAfterlifeYears caps the Afterlife years one measured Soul plays (it stays in the default Pursuit).
const ledgerAfterlifeYears = 60

// LedgerReport is the density of the ledger: lines (entries of a year) per year, by stream.
type LedgerReport struct {
	Souls                int
	LifeYears, LifeLines int
	LifeByKind           map[string]int // entry kind ("" is a card's own line)
	DecadeYears          [12]int        // Life years by decade of age (0-9, 10-19, ...; the last holds 110 and over)
	DecadeLines          [12]int
	AfterYears           int
	AfterLines           int
	AfterByKind          map[string]int
	RealmYears           map[string]int // Afterlife years by Realm
	RealmMoments         map[string]int // Afterlife Moment lines by Realm
}

// LifePerYear is the mean number of ledger lines per Life year.
func (r LedgerReport) LifePerYear() float64 { return rate(r.LifeLines, r.LifeYears) }

// AfterPerYear is the mean number of ledger lines per Afterlife year.
func (r LedgerReport) AfterPerYear() float64 { return rate(r.AfterLines, r.AfterYears) }

// LedgerSimulate plays `souls` Souls, each one Life (default Pursuit, random answers) and the first
// years of its Afterlife, and counts the ledger lines of every year.
func LedgerSimulate(c *content.Bundle, souls int, seed uint64) (LedgerReport, error) {
	res := make([]LedgerReport, souls)
	errs := make([]error, souls)
	var wg sync.WaitGroup
	workers := runtime.NumCPU()
	for wk := range workers {
		wg.Go(func() {
			for i := wk; i < souls; i += workers {
				res[i], errs[i] = ledgerSoul(c, seed+uint64(i))
			}
		})
	}
	wg.Wait()
	out := LedgerReport{LifeByKind: map[string]int{}, AfterByKind: map[string]int{}, RealmYears: map[string]int{}, RealmMoments: map[string]int{}}
	for i, r := range res {
		if errs[i] != nil {
			return LedgerReport{}, errs[i]
		}
		out.Souls++
		out.LifeYears += r.LifeYears
		out.LifeLines += r.LifeLines
		for d := range out.DecadeYears {
			out.DecadeYears[d] += r.DecadeYears[d]
			out.DecadeLines[d] += r.DecadeLines[d]
		}
		out.AfterYears += r.AfterYears
		out.AfterLines += r.AfterLines
		for k, n := range r.LifeByKind {
			out.LifeByKind[k] += n
		}
		for k, n := range r.RealmYears {
			out.RealmYears[k] += n
		}
		for k, n := range r.RealmMoments {
			out.RealmMoments[k] += n
		}
		for k, n := range r.AfterByKind {
			out.AfterByKind[k] += n
		}
	}
	return out, nil
}

func ledgerSoul(c *content.Bundle, seed uint64) (LedgerReport, error) {
	r := LedgerReport{LifeByKind: map[string]int{}, AfterByKind: map[string]int{}, RealmYears: map[string]int{}, RealmMoments: map[string]int{}}
	pick := rand.New(rand.NewPCG(seed, 0x3c6ef372fe94f82b))
	year := c.World.From + pick.IntN(c.World.LastBirth-c.World.From+1)
	s, err := engine.StartSoul(c, seed, engine.Birth{Year: year})
	if err != nil {
		return r, err
	}
	count := func(years []engine.Year, afterlife bool) {
		for _, y := range years {
			if afterlife {
				r.RealmYears[y.RealmID]++
				r.AfterYears++
			} else {
				r.LifeYears++
			}
			if !afterlife {
				d := min(y.Age/10, len(r.DecadeYears)-1)
				r.DecadeYears[d]++
				r.DecadeLines[d] += len(y.Entries)
			}
			for _, e := range y.Entries {
				if afterlife {
					r.AfterLines++
					r.AfterByKind[e.Kind]++
					if e.Kind == engine.KindMoment {
						r.RealmMoments[y.RealmID]++
					}
				} else {
					r.LifeLines++
					r.LifeByKind[e.Kind]++
				}
			}
		}
	}
	answer := func() (bool, error) {
		d := s.Pending()
		if d == nil {
			return false, nil
		}
		_, err := s.Choose(d.Choices[pick.IntN(len(d.Choices))].ID)
		return true, err
	}
	for s.Stage() == engine.StageLife {
		if ok, err := answer(); err != nil {
			return r, err
		} else if ok {
			continue
		}
		ys := s.Advance()
		count(ys, false)
		if len(ys) == 0 && s.Pending() == nil {
			break
		}
	}
	if s.Stage() != engine.StageJudgment || s.Verdict().Dissolution {
		return r, nil
	}
	if _, err := s.Choose(engine.ChoiceContinue); err != nil {
		return r, err
	}
	for s.Stage() == engine.StageAfterlife && r.AfterYears < ledgerAfterlifeYears {
		if ok, err := answer(); err != nil {
			return r, err
		} else if ok {
			continue
		}
		ys := s.Advance()
		count(ys, true)
		if len(ys) == 0 && s.Pending() == nil {
			break
		}
	}
	return r, nil
}
