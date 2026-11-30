// Package balance runs bulk simulations of Lives to check that the proof paths are balanced
// (design: Life, "balanced by bulk simulation"). It drives the engine through its public API
// only: the Pursuit is forced, with a matching proof Occupation where available.
//
// The package is not internal so that tools/balancesim (a separate module) can use it.
package balance

import (
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// BirthCohort constrains births to one Territory and an inclusive year range.
// The zero value draws births across the whole world and timeline.
type BirthCohort struct {
	Territory string
	From, To  int
}

// Config selects what to simulate.
type Config struct {
	Pursuit         string // main Pursuit forced from the first year it is available
	Lives           int
	Seed            uint64 // Life i uses seed Seed+i
	Workers         int    // 0 = one per CPU
	Cohort          BirthCohort
	WithInvestments bool // play one optional investment round on a seeded sample
}

// Dist summarises the distribution of one Legacy axis over the simulated Lives.
type Dist struct {
	Median, Mean, P10, P90 float64
	Std                    float64 // standard deviation
	// Low10 is the mean of the lowest 10% (how hard the worst Lives fall). Unlike P10 it does not stick
	// to one value shared by many Lives (e.g. those that die right after entering a path).
	Low10 float64
}

// Spread is the standard deviation: unlike the P10–P90 width it also sees the tails, where a
// dark path's jackpots and ruins live.
func (d Dist) Spread() float64 { return d.Std }

// MinYearsOnPath is how long a Life must walk the path to be counted in the distributions.
// One year: every Life that entered the path counts, including those it killed early, so a
// deadly path cannot look balanced by dropping its dead (survivorship bias).
const MinYearsOnPath = 1

// Composite is the key of the unweighted mean of the six Legacy axes in Report.Axes.
const Composite = "composite"

// AxisNames lists the Legacy axes in display order, then the composite.
var AxisNames = []string{"wealth", "power", "longevity", "happiness", "lineage", "historical_mark", Composite}

// ArrestPrefix marks the ids of arrest cards: their choices are the arrest continuations.
const ArrestPrefix = "arrest"

// Report is the result of simulating Config.Lives Lives of one Pursuit.
type Report struct {
	Pursuit string
	Lives   int
	Cohort  BirthCohort
	// Started is the number of Lives that spent at least MinYearsOnPath years on the path.
	// Lives that died before the path opened (childhood) never chose it and are left out.
	Started int
	Axes    map[string]Dist
	BySex   map[string]SexReport
	// MedianLifeYears and MedianDecisionCards describe all sampled Lives, including those
	// that died before the Pursuit opened.
	MedianLifeYears     float64
	MedianDecisionCards float64
	// YearsPerCard is the average number of years (from age 5) lived per decision card.
	YearsPerCard float64
	// YearsPerRandomCard is the same average counting only the cards of the ordinary random draw: the ones
	// that skip the event-chance roll by design (major events, cards of a brief, planned and follow-up
	// cards) are left out, so it measures the pacing of the draw itself.
	YearsPerRandomCard float64
	// ChildhoodCards is the average number of cards per Life at ages 5–13.
	ChildhoodCards float64
	// NeverCaught is the share of Lives that never reached an arrest card.
	NeverCaught float64
	// Continuations counts the choices taken on arrest cards ("<card>/<choice>").
	Continuations map[string]int
	Investments   InvestmentUsage
}

// InvestmentUsage counts successful optional actions in a proof-path run.
type InvestmentUsage struct {
	Assets, Habits                   int
	BrightSpends, DarkSpends         int
	BrightBusinesses, DarkBusinesses int
}

// SexReport describes the Lives that entered the path.
type SexReport struct {
	Started   int
	Composite Dist
}

type life struct {
	sex          string
	axes         [7]float64
	cards, years int
	randomCards  int // cards, less those that skip the event-chance roll
	childCards   int
	arrested     bool
	onPath       int // years lived with the forced Pursuit as the main one
	conts        []string
	investments  InvestmentUsage
}

func birthRange(c *content.Bundle, cohort BirthCohort) (int, int, error) {
	from, to := c.World.From, c.World.LastBirth // a random birth is never after the present (ADR 0026)
	if cohort != (BirthCohort{}) {
		to = c.World.To // an explicit cohort may still be born in any timeline year
		if c.World.Territory(cohort.Territory) == nil {
			return 0, 0, fmt.Errorf("unknown cohort Territory %q", cohort.Territory)
		}
		if cohort.From < from || cohort.To > to || cohort.From > cohort.To {
			return 0, 0, fmt.Errorf("cohort birth years %d–%d outside %d–%d", cohort.From, cohort.To, from, to)
		}
		from, to = cohort.From, cohort.To
	}
	return from, to, nil
}

// Simulate runs the Lives of one Pursuit and summarises them.
func Simulate(c *content.Bundle, cfg Config) (Report, error) {
	from, to, err := birthRange(c, cfg.Cohort)
	if err != nil {
		return Report{}, err
	}
	var job *content.Occupation
	for _, occupation := range c.Occupations {
		if occupation.Pursuit == cfg.Pursuit && occupation.ProofPath {
			job = occupation
			break
		}
	}
	direct := drawnDirectly(c)
	res := make([]life, cfg.Lives)
	errs := make([]error, cfg.Lives)
	workers := cfg.Workers
	if workers <= 0 {
		workers = runtime.NumCPU()
	}
	// Births span the real timeline, but the simulated world runs on past its last year (the tables
	// hold their last values): the End of the Three Worlds would cut late-born Lives short on every
	// path alike, which only adds noise to the comparison of paths.
	open := *c
	w := *c.World
	w.To += endlessWorldYears
	open.World = &w
	// A bulk run allocates short-lived environments by the gigabyte; collecting less often, with the live heap
	// small next to the garbage, cuts about a quarter of its wall time.
	defer debug.SetGCPercent(debug.SetGCPercent(400))
	var wg sync.WaitGroup
	for wk := range workers {
		wg.Go(func() {
			for i := wk; i < cfg.Lives; i += workers {
				seed := cfg.Seed + uint64(i)
				year := from + int(rand.New(rand.NewPCG(seed, 0xbb67ae8584caa73b)).IntN(to-from+1))
				birth := engine.Birth{Year: year, Territory: cfg.Cohort.Territory}
				res[i], errs[i] = runLife(&open, direct, cfg.Pursuit, job, seed, birth, cfg.WithInvestments)
			}
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return Report{}, err
		}
	}
	return summarise(cfg, res), nil
}

// endlessWorldYears pushes the simulated world's last year out of reach of any Life.
const endlessWorldYears = 200

func runLife(c *content.Bundle, direct map[string]bool, target string, job *content.Occupation, seed uint64, birth engine.Birth, investments bool) (life, error) {
	var out life
	pick := rand.New(rand.NewPCG(seed, 0x6a09e667f3bcc909))
	l, err := engine.Start(c, seed, birth)
	if err != nil {
		return out, err
	}
	out.sex = l.Origin().Sex
	def := c.DefaultPursuit().ID
	// Sample the optional Family Pursuit for half of the Lives on paths without
	// spouse encounters. The monk sample models celibacy.
	withFamily := false
	if p := c.Pursuit(target); seed%2 == 0 && p != nil && target != "monk" {
		withFamily = !slices.ContainsFunc(p.Meets, func(m content.Meet) bool {
			return m.Role == content.RoleSpouse
		})
	}
	for l.Status() != engine.Dead {
		if l.Status() == engine.Deciding {
			d := l.Pending()
			if age := l.Age(); age >= 5 {
				out.cards++
				if !direct[d.EventID] {
					out.randomCards++
				}
				if age <= 13 {
					out.childCards++
				}
			}
			if strings.HasPrefix(d.EventID, ArrestPrefix) {
				out.arrested = true
			}
			ch := content.JobDeclineID
			if d.EventID != content.JobOfferID {
				ch = d.Choices[pick.IntN(len(d.Choices))].ID
				if withFamily && wantsFamily(d.EventID) && !investments {
					ch = d.Choices[0].ID // the first answer of the love arc's cards is the one that goes forward
				}
			}
			if _, err := l.Choose(ch); err != nil {
				return out, err
			}
			if strings.HasPrefix(d.EventID, ArrestPrefix) {
				out.conts = append(out.conts, d.EventID+"/"+ch)
			}
			continue
		}
		main := def
		secondary := ""
		for _, p := range l.Pursuits() {
			if p.ID == target && p.Available {
				main = target
				out.onPath++
			}
			if withFamily && p.ID == "family" && p.Available {
				secondary = p.ID
			}
		}
		// Steps the current year and applies the Pursuit from the next one.
		at := l.Year()
		// An error after the year ran (the Pursuit closed with the new year) is harmless.
		if err := l.SetPursuit(at, main, secondary); err != nil && l.Year() == at && l.Status() == engine.Running {
			return out, err
		}
		if job != nil && main == target && at-birth.Year >= 18 && l.Status() != engine.Dead {
			if takeProofOccupation(l, job.ID, at) {
				out.cards++
				out.randomCards++
			}
		}
		if investments && seed%4 == 0 && at-birth.Year == 23 && l.Status() != engine.Dead {
			dark := job != nil && job.Kind == "dark"
			usage, err := takeProofInvestments(l, dark)
			if err != nil {
				return out, err
			}
			out.investments = usage
		}
	}
	out.years = l.Age()
	lg := l.Legacy()
	a := [6]float64{
		float64(lg.Wealth), float64(lg.Power), float64(lg.Longevity),
		float64(lg.Happiness), float64(lg.Lineage), float64(lg.HistoricalMark),
	}
	var sum float64
	for i, v := range a {
		out.axes[i] = v
		sum += v
	}
	out.axes[6] = sum / 6
	return out, nil
}

func summarise(cfg Config, res []life) Report {
	r := Report{Pursuit: cfg.Pursuit, Lives: len(res), Cohort: cfg.Cohort, Axes: map[string]Dist{}, Continuations: map[string]int{}}
	var cards, random, years, child, caught int
	lifeYears, lifeCards := make([]int, len(res)), make([]int, len(res))
	for i, l := range res {
		r.Investments.Assets += l.investments.Assets
		r.Investments.Habits += l.investments.Habits
		r.Investments.BrightSpends += l.investments.BrightSpends
		r.Investments.DarkSpends += l.investments.DarkSpends
		r.Investments.BrightBusinesses += l.investments.BrightBusinesses
		r.Investments.DarkBusinesses += l.investments.DarkBusinesses
		cards += l.cards
		random += l.randomCards
		years += max(0, l.years-5)
		lifeYears[i], lifeCards[i] = l.years, l.cards
		child += l.childCards
		if l.arrested {
			caught++
		}
		for _, k := range l.conts {
			r.Continuations[k]++
		}
	}
	if cards > 0 {
		r.YearsPerCard = float64(years) / float64(cards)
	}
	if random > 0 {
		r.YearsPerRandomCard = float64(years) / float64(random)
	}
	r.MedianLifeYears, r.MedianDecisionCards = median(lifeYears), median(lifeCards)
	r.ChildhoodCards = float64(child) / float64(len(res))
	r.NeverCaught = 1 - float64(caught)/float64(len(res))
	var started []life
	for _, l := range res {
		if l.onPath >= MinYearsOnPath {
			started = append(started, l)
		}
	}
	r.Started = len(started)
	groups := map[string][]float64{}
	for _, l := range started {
		groups[l.sex] = append(groups[l.sex], l.axes[6])
	}
	r.BySex = make(map[string]SexReport, len(groups))
	for sex, values := range groups {
		r.BySex[sex] = SexReport{Started: len(values), Composite: distribution(values)}
	}
	if len(started) == 0 {
		return r // no Life reached the path: no distribution to report
	}
	for i, name := range AxisNames {
		vals := make([]float64, len(started))
		for j, l := range started {
			vals[j] = l.axes[i]
		}
		r.Axes[name] = distribution(vals)
	}
	return r
}

func takeProofInvestments(l *engine.Life, dark bool) (InvestmentUsage, error) {
	business, spend, habit := "vegetable_stall", "help_neighbor", "start_tobacco"
	if dark {
		business, spend, habit = "gambling_den", "bribe", "start_gambling"
	}
	var used InvestmentUsage
	for _, id := range []string{business, spend, habit, "boat"} {
		var option engine.SpendOption
		if id == business {
			// A business is no longer a purchase row: the simulation opens it with the direct action, which
			// refuses when neither savings nor a loan can pay for it.
			if _, err := l.Choose(engine.BusinessActionID(l.Money().Year, id)); err != nil {
				continue
			}
			option.Dark = dark
		} else {
			options := l.Investments().Options
			i := slices.IndexFunc(options, func(o engine.SpendOption) bool { return o.ID == id && o.Affordable })
			if i == -1 {
				continue
			}
			option = options[i]
			if _, err := l.Choose(option.ChoiceID); err != nil {
				return used, fmt.Errorf("proof path investment %q: %w", id, err)
			}
		}
		switch id {
		case business:
			card := l.Pending()
			if _, err := l.Choose(card.Choices[0].ID); err != nil {
				return used, fmt.Errorf("proof path financing %q: %w", id, err)
			}
			if option.Dark {
				used.DarkBusinesses++
			} else {
				used.BrightBusinesses++
			}
		case spend, habit:
			if option.Dark {
				used.DarkSpends++
			} else {
				used.BrightSpends++
			}
			if id == habit {
				used.Habits++
			}
		default:
			used.Assets++
		}
	}
	return used, nil
}

func distribution(vals []float64) Dist {
	var sum float64
	for _, v := range vals {
		sum += v
	}
	mean := sum / float64(len(vals))
	var sq float64
	for _, v := range vals {
		sq += (v - mean) * (v - mean)
	}
	slices.Sort(vals)
	q := func(p float64) float64 { return vals[min(len(vals)-1, int(p*float64(len(vals))))] }
	low := vals[:max(1, len(vals)/10)]
	var lowSum float64
	for _, v := range low {
		lowSum += v
	}
	return Dist{Median: q(0.5), Mean: mean, P10: q(0.1), P90: q(0.9), Std: math.Sqrt(sq / float64(len(vals))), Low10: lowSum / float64(len(low))}
}

// wantsFamily is true for the cards of the love and family arc that move a relationship forward (meeting,
// marrying, having a child). A Life that took the Family Pursuit answers them with their first choice, except
// in a proof-path comparison (WithInvestments), whose Lives answer every card at random as the gates were tuned;
// every other card is answered at random. Without it a random answer ends a quarter of the dating
// and a third of the engagements, and barely one Life in forty has a child.
func wantsFamily(eventID string) bool {
	for _, prefix := range []string{"love_meet_", "love_arranged_", "love_propose", "love_child_"} {
		if strings.HasPrefix(eventID, prefix) {
			return true
		}
	}
	return false
}

// drawnDirectly lists the cards that skip the event-chance roll by design: defining events (salience major), rites
// of passage (salience passage),
// cards that follow a brief, and planned or follow-up cards (the targets of a `plan`, and `planned: true`).
func drawnDirectly(c *content.Bundle) map[string]bool {
	out := map[string]bool{}
	planTo := func(h *content.PlanHook) {
		if h != nil {
			out[h.Event] = true
		}
	}
	outcomes := func(os []content.Outcome) {
		for _, o := range os {
			planTo(o.Plan)
		}
	}
	for _, e := range c.Events {
		outcomes(e.Outcomes)
		for _, ch := range e.Choices {
			outcomes(ch.Outcomes)
		}
	}
	for _, s := range c.Investment.Spends {
		planTo(s.Plan)
	}
	for _, e := range c.Events {
		if e.Salience == content.SalienceMajor || e.Salience == content.SaliencePassage || e.Brief != "" || e.Planned {
			out[e.ID] = true
		}
	}
	return out
}
