package content

import (
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// The emigration route table (ADR 0016, content/routes.yml). Each route is one way abroad: a destination Territory, a
// kind of file (work, study, marriage) and the places of origin it was open to, each with its years. The loader turns
// every route into a choice of the route board card (RouteBoardID), whose `when` it writes from the table, and the
// engine offers at most Offers of the open routes a year, drawn by the flow of real migrants between the two places.
// The gates after the board read the `abroad_route` fact, whose values are the route ids.

// RouteBoardID is the card whose choices the route table fills; RouteArrivalID the card that moves the Life, with
// one outcome per route (picked by an odds line on `facts.abroad_route == "<id>"`).
const (
	RouteBoardID   = "abroad_scout"
	RouteArrivalID = "abroad_arrive"
)

// Route kinds.
const (
	RouteWork     = "work"
	RouteEducate  = "education"
	RouteMarriage = "marriage"
	RouteResettle = "resettlement" // an agreed departure programme, such as the Orderly Departure Program
)

// RouteBook is content/routes.yml.
type RouteBook struct {
	Offers int      `yaml:"offers"` // most routes the board offers a year
	Floor  float64  `yaml:"floor"`  // flow weight of a pair with no flow row
	Routes []*Route `yaml:"routes"`
	// Needs is the line under a route on the board, per kind: what the gates after it weigh, so the player knows
	// what to build before applying (2026-11-30 playtest). A route's own `needs` replaces it.
	Needs map[string]string `yaml:"needs"`
	// Flows is a rough index of migrants from an origin (Country or Territory id) to a destination Territory, by the
	// first year of each span: the weight a year takes is the one of the latest span that has begun.
	Flows map[string]map[string]map[int]float64 `yaml:"flows"`
}

// Route is one way abroad.
type Route struct {
	ID     string  `yaml:"id"`     // the abroad_route value it sets
	To     string  `yaml:"to"`     // destination Territory
	Kind   string  `yaml:"kind"`   // work, education, marriage or resettlement
	Label  string  `yaml:"label"`  // the choice on the board
	Text   string  `yaml:"text"`   // the outcome line
	Then   string  `yaml:"then"`   // the first gate (default abroad_exit_check)
	Ages   []int   `yaml:"ages"`   // [min, max], both included
	Weight float64 `yaml:"weight"` // relative weight among routes of the same pair (default 1)
	When   string  `yaml:"when"`   // an extra condition on top of the origins
	Needs  string  `yaml:"needs"`  // the line under the choice (default: the book's needs for its kind)
	// From lists the origins (a Country or Territory id) the route was open to, each with its years and an optional
	// condition (for example a Polity).
	From map[string]RouteOrigin `yaml:"from"`
}

// RouteOrigin is the years ([from] or [from, to]) a route was open to one origin, and an optional condition.
type RouteOrigin struct {
	Years []int  `yaml:"years"`
	When  string `yaml:"when"`
}

// UnmarshalYAML accepts the short form `[from, to]` (or `[from]`) as well as `{years: [..], when: ".."}`.
func (o *RouteOrigin) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.SequenceNode {
		return n.Decode(&o.Years)
	}
	type plain RouteOrigin
	return n.Decode((*plain)(o))
}

// Route looks a route up by id (nil if unknown).
func (b *Bundle) Route(id string) *Route {
	if b.Routes == nil {
		return nil
	}
	for _, r := range b.Routes.Routes {
		if r.ID == id {
			return r
		}
	}
	return nil
}

// FlowWeight is the weight of route r for a Life living in Territory terr in year: the route's own weight times the
// flow index from the Territory (or, failing that, its Country) to the destination.
func (b *Bundle) FlowWeight(r *Route, terr *Territory, year int) float64 {
	w := r.Weight
	if w == 0 {
		w = 1
	}
	flow := -1.0
	for _, origin := range []string{terr.ID, terr.Country} {
		if spans, ok := b.Routes.Flows[origin][r.To]; ok {
			flow = spanValue(spans, year)
			break
		}
	}
	if flow < 0 {
		flow = b.Routes.Floor
	}
	return w * max(flow, b.Routes.Floor)
}

func spanValue(spans map[int]float64, year int) float64 {
	best, v := -1, 0.0
	for from, x := range spans {
		if from <= year && from > best {
			best, v = from, x
		}
	}
	return v
}

func (b *Bundle) loadRoutes(raw []byte, bad func(error)) {
	if raw == nil {
		return
	}
	var book RouteBook
	if err := decode(raw, &book); err != nil {
		bad(err)
		return
	}
	b.Routes = &book
	if book.Offers < 1 || book.Floor <= 0 {
		bad(fmt.Errorf("offers must be at least 1 and floor above 0"))
	}
	seen := map[string]bool{}
	for _, r := range book.Routes {
		switch {
		case r == nil || r.ID == "" || seen[r.ID]:
			bad(fmt.Errorf("a route needs a unique id"))
			continue
		case b.World.Territory(r.To) == nil:
			bad(fmt.Errorf("route %q: unknown destination %q", r.ID, r.To))
		case r.Kind != RouteWork && r.Kind != RouteEducate && r.Kind != RouteMarriage && r.Kind != RouteResettle:
			bad(fmt.Errorf("route %q: kind %q is not work, education, marriage or resettlement", r.ID, r.Kind))
		case r.Label == "" || r.Text == "" || len(r.From) == 0 || len(r.Ages) != 2 || r.Ages[0] > r.Ages[1] || r.Weight < 0:
			bad(fmt.Errorf("route %q needs a label, a text, origins, ages [min, max] and a weight of 0 or more", r.ID))
		}
		seen[r.ID] = true
		for origin, o := range r.From {
			if !b.isPlace(origin) || origin == r.To || len(o.Years) < 1 || len(o.Years) > 2 || len(o.Years) == 2 && o.Years[0] > o.Years[1] {
				bad(fmt.Errorf("route %q: origin %q needs a known place other than the destination and years [from] or [from, to]", r.ID, origin))
			}
		}
		if f := b.Fact("abroad_route"); f == nil || f.Value(r.ID) == nil {
			bad(fmt.Errorf("route %q is not a value of the fact abroad_route (facts.yml)", r.ID))
		}
	}
	for origin, dests := range book.Flows {
		if !b.isPlace(origin) {
			bad(fmt.Errorf("flows: unknown origin %q", origin))
		}
		for to, spans := range dests {
			if b.World.Territory(to) == nil {
				bad(fmt.Errorf("flows %s: unknown destination %q", origin, to))
			}
			for _, v := range spans {
				if v < 0 {
					bad(fmt.Errorf("flows %s -> %s: negative index", origin, to))
				}
			}
		}
	}
}

// isPlace reports whether id names a Territory or a Country.
func (b *Bundle) isPlace(id string) bool {
	if b.World.Territory(id) != nil {
		return true
	}
	return b.World.HasCountry(id)
}

// attachRoutes appends one choice per route to the route board card, with the `when` the table describes.
func (b *Bundle) attachRoutes(bad func(error)) {
	if b.Routes == nil {
		return
	}
	board := b.byID[RouteBoardID]
	if board == nil {
		bad(fmt.Errorf("routes.yml needs the card %q", RouteBoardID))
		return
	}
	arrive := b.byID[RouteArrivalID]
	board.routes = map[string]bool{}
	var choices []Choice
	for _, r := range b.Routes.Routes {
		if r == nil || r.ID == "" {
			continue
		}
		then := r.Then
		if then == "" {
			then = "abroad_exit_check"
		}
		needs := r.Needs
		if needs == "" {
			needs = b.Routes.Needs[r.Kind]
		}
		if needs == "" {
			bad(fmt.Errorf("route %q: no needs line for its kind %q", r.ID, r.Kind))
		}
		choices = append(choices, Choice{ID: r.ID, Label: r.Label, Detail: needs, When: b.routeWhen(r), Outcomes: []Outcome{{
			Weight: 1, Text: r.Text, Facts: &FactHook{SetValues: map[string]string{"abroad_route": r.ID}}, Then: then,
		}}})
		board.routes[r.ID] = true
		if !arrives(arrive, r.ID) {
			bad(fmt.Errorf("route %q has no outcome in %q that reads facts.abroad_route == %q", r.ID, RouteArrivalID, r.ID))
		}
	}
	board.Choices = append(choices, board.Choices...) // the routes first, the card's own choices (reunion, later) after
}

// arrives reports whether the arrival card has an outcome picked for route id.
func arrives(e *Event, id string) bool {
	if e == nil {
		return false
	}
	want := fmt.Sprintf("facts.abroad_route == %q", id)
	for _, o := range e.Outcomes {
		for _, odd := range o.Odds {
			if strings.Contains(odd.When, want) {
				return true
			}
		}
	}
	return false
}

// routeWhen writes the condition of a route: not in the destination, of age, and in one of its origins in its years.
func (b *Bundle) routeWhen(r *Route) string {
	origins := make([]string, 0, len(r.From))
	for origin := range r.From {
		origins = append(origins, origin)
	}
	sort.Strings(origins)
	var clauses []string
	for _, origin := range origins {
		o := r.From[origin]
		var place string
		if b.World.Territory(origin) != nil {
			place = fmt.Sprintf("territory == %q", origin)
		} else {
			var ids []string
			for _, t := range b.World.Territories {
				if t.Country == origin {
					ids = append(ids, fmt.Sprintf("%q", t.ID))
				}
			}
			place = "territory in [" + strings.Join(ids, ", ") + "]"
		}
		c := fmt.Sprintf("%s && year >= %d", place, o.Years[0])
		if len(o.Years) == 2 {
			c += fmt.Sprintf(" && year <= %d", o.Years[1])
		}
		if o.When != "" {
			c += " && (" + o.When + ")"
		}
		clauses = append(clauses, "("+c+")")
	}
	w := fmt.Sprintf("territory != %q && age >= %d && age <= %d && (%s)", r.To, r.Ages[0], r.Ages[1], strings.Join(clauses, " || "))
	if r.When != "" {
		w += " && (" + r.When + ")"
	}
	if r.Kind == RouteMarriage { // one marries abroad only while unwed (2026-12-01 playtest: a wife was offered a Korean match)
		w += " && alive.spouse == 0"
	}
	return w
}

// IsRouteChoice reports whether choiceID on this card comes from the route table.
func (e *Event) IsRouteChoice(choiceID string) bool { return e.routes[choiceID] }
