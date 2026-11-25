// Package engine simulates a Life. Pure Go, no I/O (ADR 0001).
//
// Deterministic: a Life's state is a function of (seed, birth year, content version,
// choice log). Replay rebuilds exactly that state.
package engine

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"

	"cestlavie/server/content"
)

// Status is the state of a Life.
type Status string

const (
	Running  Status = "running"
	Deciding Status = "deciding" // stopped at a decision card, waiting for Choose
	Dead     Status = "dead"
)

// Stats are the core stats, 0–100.
type Stats struct {
	Health    int `json:"health"`
	Happiness int `json:"happiness"`
	Relations int `json:"relations"`
	Knowledge int `json:"knowledge"`
}

// Effect is a change to one stat.
type Effect struct {
	Stat  string `json:"stat"`
	Delta int    `json:"delta"`
}

// Entry is one event line within a year.
type Entry struct {
	EventID string   `json:"event_id"`
	Title   string   `json:"title,omitempty"`
	Text    string   `json:"text"`
	Effects []Effect `json:"effects,omitempty"`
}

// ChoiceOption is a displayed option of a decision card.
type ChoiceOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Decision is the pending decision card.
type Decision struct {
	EventID string         `json:"event_id"`
	Title   string         `json:"title"`
	Text    string         `json:"text"`
	Choices []ChoiceOption `json:"choices"`
}

// Year is the result of simulating one year.
type Year struct {
	Year     int       `json:"year"`
	Age      int       `json:"age"`
	Entries  []Entry   `json:"entries,omitempty"`
	Decision *Decision `json:"decision,omitempty"`
	Died     bool      `json:"died,omitempty"`
	Stats    Stats     `json:"stats"` // after the year's effects (before the choice if there is a card)
}

// Life is a running Life.
type Life struct {
	c         *content.Bundle
	rng       *rand.Rand
	birthYear int
	origin    Origin
	terr      *content.Territory
	hazard    float64 // individual death-hazard modifier (Birth Standing, income fifth)
	year      int
	stats     Stats
	status    Status
	used      map[string]bool
	queue     []string
	pending   *content.Event
	started   bool // whether the birth year (age 0) has been emitted
	cur       *Year
}

// Start begins a new Life. The zero Birth draws the year (uniformly over the World range) and
// the Territory (by the real births of that year); a set field overrides the draw. Birth
// Standing, Faith and income fifth are then drawn from the Territory–year.
func Start(c *content.Bundle, seed uint64, b Birth) (*Life, error) {
	s := c.Life.StartStats
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	o, t, hazard, err := draw(c, rng, b)
	if err != nil {
		return nil, err
	}
	return &Life{
		c:         c,
		rng:       rng,
		birthYear: o.Year,
		origin:    o,
		terr:      t,
		hazard:    hazard,
		year:      o.Year,
		stats:     Stats{s[content.StatHealth], s[content.StatHappiness], s[content.StatRelations], s[content.StatKnowledge]},
		status:    Running,
		used:      map[string]bool{},
	}, nil
}

// Origin returns where, when and into what the Life was born.
func (l *Life) Origin() Origin { return l.origin }

// Territory returns the Territory the Life was born in.
func (l *Life) Territory() *content.Territory { return l.terr }

// Status returns the current status.
func (l *Life) Status() Status { return l.status }

// Stats returns the current stats.
func (l *Life) Stats() Stats { return l.stats }

// Year returns the Life's current year.
func (l *Life) Year() int { return l.year }

// Age returns the current age.
func (l *Life) Age() int { return l.year - l.birthYear }

// Pending returns the pending decision card (nil if none).
func (l *Life) Pending() *Decision {
	if l.pending == nil {
		return nil
	}
	return decisionOf(l.pending)
}

// Advance simulates year after year until a decision card or death and returns the years
// run. Called while a decision is pending, it returns that same card without advancing.
func (l *Life) Advance() []Year {
	var out []Year
	switch l.status {
	case Dead:
		return nil
	case Deciding:
		return []Year{*l.cur}
	}
	for l.status == Running {
		out = append(out, l.step())
	}
	return out
}

// Choose applies a choice to the pending decision card and returns the outcome lines.
func (l *Life) Choose(choiceID string) ([]Entry, error) {
	if l.status != Deciding {
		return nil, fmt.Errorf("no pending decision card (status %s)", l.status)
	}
	var ch *content.Choice
	for i := range l.pending.Choices {
		if l.pending.Choices[i].ID == choiceID {
			ch = &l.pending.Choices[i]
		}
	}
	if ch == nil {
		return nil, fmt.Errorf("choice %q does not belong to card %q", choiceID, l.pending.ID)
	}
	e := l.resolve(l.pending.ID, "", ch.Outcomes)
	l.pending, l.cur = nil, nil
	l.status = Running
	l.year++
	return []Entry{e}, nil
}

// Replay rebuilds a Life from seed + birth + choice log, stopping right after the last choice
// (before the next Advance). Each choice is applied to the card the simulation stops at. Pass
// the resolved Origin year and Territory as the Birth to rebuild a stored Life.
func Replay(c *content.Bundle, seed uint64, b Birth, choices []string) (*Life, error) {
	l, err := Start(c, seed, b)
	if err != nil {
		return nil, err
	}
	for i, id := range choices {
		l.Advance()
		if _, err := l.Choose(id); err != nil {
			return nil, fmt.Errorf("replay choice #%d: %w", i, err)
		}
	}
	return l, nil
}

// step simulates exactly one year.
func (l *Life) step() Year {
	age := l.Age()
	y := Year{Year: l.year, Age: age}

	if !l.started {
		l.started = true
		y.Entries = append(y.Entries, Entry{EventID: "birth", Text: l.c.Life.BirthText})
	}

	// Mortality: the Territory–year table at this age, scaled by the individual hazard modifier
	// (Birth Standing, income fifth) and by Health relative to its starting value.
	m := &l.terr.At(l.year).Mortality
	q := m.Q(age)
	if l.stats.Health <= 0 {
		q = 1
	} else {
		healthMod := 1 + float64(l.c.Life.StartStats[content.StatHealth]-l.stats.Health)/100
		q = 1 - math.Pow(1-q, l.hazard*math.Max(healthMod, 0.2))
	}
	if l.rng.Float64() < q {
		y.Entries = append(y.Entries, Entry{EventID: "death", Text: l.c.Life.DeathText})
		y.Died = true
		y.Stats = l.stats
		l.status = Dead
		return y
	}
	if age == 0 { // a newborn has no events
		y.Stats = l.stats
		l.year++
		return y
	}

	if ev := l.pickEvent(); ev != nil {
		l.used[ev.ID] = true
		if len(ev.Choices) > 0 {
			l.pending = ev
			l.status = Deciding
			y.Decision = decisionOf(ev)
			y.Stats = l.stats
			l.cur = &y
			return y
		}
		y.Entries = append(y.Entries, l.resolve(ev.ID, ev.Title, ev.Outcomes))
	}
	y.Stats = l.stats
	l.year++
	return y
}

// pickEvent takes a queued follow-up first, then draws at random by weight.
func (l *Life) pickEvent() *content.Event {
	if len(l.queue) > 0 {
		id := l.queue[0]
		l.queue = l.queue[1:]
		return l.c.Event(id)
	}
	if l.rng.Float64() >= l.c.Life.EventChance {
		return nil
	}
	env := content.Env{
		Age: l.Age(), Year: l.year,
		Health: l.stats.Health, Happiness: l.stats.Happiness,
		Relations: l.stats.Relations, Knowledge: l.stats.Knowledge,
	}
	var cands []*content.Event
	var total float64
	for _, e := range l.c.Events {
		if l.used[e.ID] && e.Once {
			continue
		}
		if ok, err := e.Eligible(env); err != nil || !ok {
			continue
		}
		cands = append(cands, e)
		total += e.Weight
	}
	if len(cands) == 0 {
		return nil
	}
	r := l.rng.Float64() * total
	for _, e := range cands {
		if r < e.Weight {
			return e
		}
		r -= e.Weight
	}
	return cands[len(cands)-1]
}

// resolve draws an outcome by weight and applies its effects.
func (l *Life) resolve(eventID, title string, outs []content.Outcome) Entry {
	var total float64
	for _, o := range outs {
		total += o.Weight
	}
	r := l.rng.Float64() * total
	pick := outs[len(outs)-1]
	for _, o := range outs {
		if r < o.Weight {
			pick = o
			break
		}
		r -= o.Weight
	}
	e := Entry{EventID: eventID, Title: title, Text: pick.Text}
	names := make([]string, 0, len(pick.Effects))
	for s := range pick.Effects {
		names = append(names, s)
	}
	sort.Strings(names)
	for _, s := range names {
		l.apply(s, pick.Effects[s])
		e.Effects = append(e.Effects, Effect{Stat: s, Delta: pick.Effects[s]})
	}
	if pick.Then != "" {
		l.queue = append(l.queue, pick.Then)
	}
	return e
}

func (l *Life) apply(stat string, d int) {
	p := map[string]*int{
		content.StatHealth: &l.stats.Health, content.StatHappiness: &l.stats.Happiness,
		content.StatRelations: &l.stats.Relations, content.StatKnowledge: &l.stats.Knowledge,
	}[stat]
	*p = max(0, min(100, *p+d))
}

func decisionOf(e *content.Event) *Decision {
	d := &Decision{EventID: e.ID, Title: e.Title, Text: e.Text}
	for _, c := range e.Choices {
		d.Choices = append(d.Choices, ChoiceOption{ID: c.ID, Label: c.Label})
	}
	return d
}
