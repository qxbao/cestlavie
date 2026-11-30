package content

import (
	"fmt"
	"slices"
)

// Disasters and seasons (ADR 0027, content/disasters.yml): a hard year comes to a Territory either as a sourced
// historical disaster (a famine, an earthquake, a great flood) or as a bad season drawn from the Territory's hazard
// table (a typhoon year on the central coast, a monsoon flood). The engine finds the year's disaster where the Life
// lives, cuts the year's income of a farming household by the kind's share (a smaller share in town), writes one
// ledger line, and lets every card read `disaster`, `disaster_event` and `disaster_hit`.

// DisasterKind is one kind of hard year and what it costs.
type DisasterKind struct {
	Name     string  `yaml:"name"`      // the Vietnamese name, for coverage and tools
	FarmLoss float64 `yaml:"farm_loss"` // the share of a farming household's income lost that year
	TownLoss float64 `yaml:"town_loss"` // the share lost by everyone else (0: town life goes on)
	FarmText string  `yaml:"farm_text"` // the ledger line of a farming household
	TownText string  `yaml:"town_text"` // the ledger line of everyone else
}

// Hazard is a chance per year of a bad season of one kind in a Territory, inside a span of years.
type Hazard struct {
	Kind   string  `yaml:"kind"`
	Chance float64 `yaml:"chance"`
	From   int     `yaml:"from"` // 0: from the start of the timeline
	To     int     `yaml:"to"`   // 0: to its end
}

// HistoricDisaster is a sourced disaster: it comes to every Life living in its Territories in its years, before any
// season is drawn.
type HistoricDisaster struct {
	ID          string   `yaml:"id"`
	Kind        string   `yaml:"kind"`
	Territories []string `yaml:"territories"`
	From        int      `yaml:"from"`
	To          int      `yaml:"to"`
	Name        string   `yaml:"name"` // the Vietnamese name, shown at the head of the line
	Text        string   `yaml:"text"` // replaces the kind's line when set
	FarmLoss    float64  `yaml:"farm_loss"`
	TownLoss    float64  `yaml:"town_loss"`
	Source      string   `yaml:"source"` // the citation (docs/data-sources.md)
}

// DisasterBook is content/disasters.yml.
type DisasterBook struct {
	Kinds   map[string]*DisasterKind `yaml:"kinds"`
	Seasons map[string][]Hazard      `yaml:"seasons"` // by Territory, in the order the yearly draw reads them
	Events  []*HistoricDisaster      `yaml:"events"`
}

// Disaster is the hard year a Territory has in one year, as the engine applies it.
type Disaster struct {
	Kind     string
	Event    string // the historical disaster's id ("" for a season)
	Name     string
	Text     string // "" for a season: the kind's line
	FarmLoss float64
	TownLoss float64
}

// Historic returns the sourced disaster of a Territory in a year, the first listed when two overlap.
func (d *DisasterBook) Historic(territory string, year int) *Disaster {
	if d == nil {
		return nil
	}
	for _, e := range d.Events {
		if year >= e.From && year <= e.To && slices.Contains(e.Territories, territory) {
			k := d.Kinds[e.Kind]
			out := &Disaster{Kind: e.Kind, Event: e.ID, Name: e.Name, Text: e.Text, FarmLoss: k.FarmLoss, TownLoss: k.TownLoss}
			if e.FarmLoss > 0 {
				out.FarmLoss = e.FarmLoss
			}
			if e.TownLoss > 0 {
				out.TownLoss = e.TownLoss
			}
			return out
		}
	}
	return nil
}

// Season returns the bad season a uniform draw u in [0, 1) gives a Territory in a year: the hazards that hold in
// that year are laid end to end in file order, so one draw decides, and none comes past their summed chance.
func (d *DisasterBook) Season(territory string, year int, u float64) *Disaster {
	if d == nil {
		return nil
	}
	edge := 0.0
	for _, h := range d.Seasons[territory] {
		if h.From > 0 && year < h.From || h.To > 0 && year > h.To {
			continue
		}
		if edge += h.Chance; u < edge {
			k := d.Kinds[h.Kind]
			return &Disaster{Kind: h.Kind, Name: k.Name, FarmLoss: k.FarmLoss, TownLoss: k.TownLoss}
		}
	}
	return nil
}

func (b *Bundle) loadDisasters(raw []byte, bad func(error)) {
	if raw == nil {
		return
	}
	var book DisasterBook
	if err := decode(raw, &book); err != nil {
		bad(err)
		return
	}
	b.Disasters = &book
	share := func(v float64) bool { return v >= 0 && v < 1 }
	for id, k := range book.Kinds {
		if k == nil || k.Name == "" || k.FarmText == "" || !share(k.FarmLoss) || !share(k.TownLoss) || k.TownLoss > 0 && k.TownText == "" {
			bad(fmt.Errorf("kind %q needs a name, a farm_text, losses in [0, 1) and a town_text when town_loss is set", id))
		}
	}
	for territory, hazards := range book.Seasons {
		if b.World.Territory(territory) == nil {
			bad(fmt.Errorf("seasons: unknown Territory %q", territory))
		}
		sum := 0.0
		for _, h := range hazards {
			if book.Kinds[h.Kind] == nil || h.Chance <= 0 || h.To > 0 && h.From > h.To {
				bad(fmt.Errorf("seasons %s: a hazard needs a known kind, a chance above 0 and from <= to", territory))
			}
			sum += h.Chance
		}
		if sum >= 0.5 {
			bad(fmt.Errorf("seasons %s: the chances add up to %.2f, at most every other year may be hard", territory, sum))
		}
	}
	seen := map[string]bool{}
	for _, e := range book.Events {
		switch {
		case e == nil || e.ID == "" || seen[e.ID]:
			bad(fmt.Errorf("a historical disaster needs a unique id"))
			continue
		case book.Kinds[e.Kind] == nil:
			bad(fmt.Errorf("disaster %q: unknown kind %q", e.ID, e.Kind))
		case e.Name == "" || e.Source == "" || len(e.Territories) == 0 || e.From < b.World.From || e.To < e.From || e.To > b.World.To:
			bad(fmt.Errorf("disaster %q needs a name, a source, Territories and years within the timeline", e.ID))
		case !share(e.FarmLoss) || !share(e.TownLoss):
			bad(fmt.Errorf("disaster %q: losses must be in [0, 1)", e.ID))
		}
		seen[e.ID] = true
		for _, t := range e.Territories {
			if b.World.Territory(t) == nil {
				bad(fmt.Errorf("disaster %q: unknown Territory %q", e.ID, t))
			}
		}
	}
}
