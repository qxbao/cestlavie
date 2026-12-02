package engine

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"cestlavie/server/content"
)

// AfterlifeMoney describes the current Cosmology's balance in its own units.
type AfterlifeMoney struct {
	CurrencyID    string
	Name          string
	Issuer        string
	Denominations []int64
	Balance       int64
}

// AfterlifeIncome records the sources of a year's Afterlife Money.
type AfterlifeIncome struct {
	Offerings int64 `json:"offerings,omitempty"`
	Role      int64 `json:"role,omitempty"`
	Pursuit   int64 `json:"pursuit,omitempty"`
}

// AfterlifeMoney returns zero when there is no active Afterlife currency.
func (s *Soul) AfterlifeMoney() AfterlifeMoney {
	if s.after == nil || s.after.cosmo.Money == nil {
		return AfterlifeMoney{}
	}
	m := s.after.cosmo.Money
	return AfterlifeMoney{
		CurrencyID: m.ID, Name: m.Name, Issuer: m.Issuer,
		Denominations: slices.Clone(m.Denominations), Balance: s.after.money,
	}
}

func (a *Afterlife) endow(l *Life) int64 {
	m := a.cosmo.Money
	if m == nil || l.market.medianIncome <= 0 {
		return 0
	}
	// The estate sets the scale of the funeral rite. The estate itself passes to the heirs.
	years := max(0, l.Money().NetWorth) / l.market.medianIncome
	amount := math.Round(years * float64(m.FuneralEndowment))
	if amount >= math.MaxInt64 {
		a.money = math.MaxInt64
	} else {
		a.money = int64(amount)
	}
	return a.money
}

func (a *Afterlife) earn(rate int64, units int) int64 {
	if units <= 0 {
		return 0
	}
	count, room := int64(units), math.MaxInt64-a.money
	earned := room
	if rate <= room/count {
		earned = rate * count
	}
	a.money += earned
	return earned
}

// AfterlifeSpendOption is a quote for the current stage and Afterlife year.
// ChoiceID is the action to submit through Choose.
type AfterlifeSpendOption struct {
	ID, ChoiceID, Title, Kind string
	Price                     int64
	Affordable                bool
	Shortfall                 int64  // what the Soul's Afterlife Money lacks for the price (0 when affordable)
	Risk                      string // low | medium | high | reckless, never a percentage; the price is spent either way
}

const afterlifeSpendPrefix = "afterlife_spend:"

// AdvanceForChoice reconstructs the state a pending decision or spending quote was issued for.
// A spending quote can be answered between cards, so it advances only to the quoted year.
func (s *Soul) AdvanceForChoice(id string) {
	if isInvestmentAction(id) {
		return // the Life applies this action at its quoted year
	}
	if !strings.HasPrefix(id, afterlifeSpendPrefix) {
		s.AdvanceToDecision()
		return
	}
	if s.stage != StageAfterlife || !s.after.inNextStretch(id) {
		return
	}
	year, _, _ := parseAfterlifeSpend(id)
	for s.stage == StageAfterlife && s.after.status == Running && s.after.year < year {
		s.after.step()
		s.settle()
	}
}

// inNextStretch tests whether a quote can belong to the next batch from this state.
func (a *Afterlife) inNextStretch(action string) bool {
	if a.cosmo.Money == nil || !strings.HasPrefix(action, afterlifeSpendPrefix) {
		return false
	}
	year, _, ok := parseAfterlifeSpend(action)
	return ok && year >= a.year && year-a.year <= stretch
}

func parseAfterlifeSpend(action string) (year int, id string, ok bool) {
	at, id, found := strings.Cut(strings.TrimPrefix(action, afterlifeSpendPrefix), ":")
	year, err := strconv.Atoi(at)
	return year, id, found && err == nil && year >= 0 && id != ""
}

// AfterlifeMoneyOptions lists the Realm-specific spending quotes for the shared panel.
func (s *Soul) AfterlifeMoneyOptions() []AfterlifeSpendOption {
	if s.after == nil {
		return nil
	}
	return s.after.moneyOptions(s.stage, s.gate)
}

func (a *Afterlife) moneyOptions(stage Stage, gate *Gate) []AfterlifeSpendOption {
	if a.cosmo.Money == nil {
		return nil
	}
	var out []AfterlifeSpendOption
	for _, o := range a.cosmo.Money.Spending {
		if a.canSpend(o, stage, gate) {
			out = append(out, AfterlifeSpendOption{
				ID: o.ID, ChoiceID: fmt.Sprintf("%s%d:%s", afterlifeSpendPrefix, a.year, o.ID),
				Title: o.Title, Kind: o.Kind, Price: o.Price, Affordable: a.money >= o.Price, Shortfall: max(0, o.Price-a.money),
				Risk: failRisk(1 - float64(o.Chance)/100),
			})
		}
	}
	return out
}

// AfterlifeDeeds returns the Deeds of the active Afterlife, or the last completed one after rebirth.
func (s *Soul) AfterlifeDeeds() []Deed {
	if s.after != nil {
		return s.after.Deeds()
	}
	if len(s.records) > 0 {
		return slices.Clone(s.records[len(s.records)-1].AfterlifeDeeds)
	}
	return nil
}

// Deeds returns a copy of the actions recorded as Deeds in this Afterlife.
func (a *Afterlife) Deeds() []Deed { return slices.Clone(a.deeds) }

func (a *Afterlife) canSpend(o content.AfterlifeSpend, stage Stage, gate *Gate) bool {
	if a.spent[o.ID] || (o.Realm != "" && o.Realm != a.realm.ID) {
		return false
	}
	running := stage == StageAfterlife && a.status == Running
	switch o.Kind {
	case content.SpendStay: // a Sentence would take the Soul next year
		env := a.env()
		return running && a.year >= a.deferUntil && slices.ContainsFunc(a.realm.Moves, func(m content.Move) bool {
			return m.Kind == content.MoveSentence && m.Holds(env)
		})
	case content.SpendCleanse:
		return running && slices.Contains(a.held, o.Target)
	case content.SpendImprint:
		return stage == StageGate && !gate.Forced && !slices.Contains(a.bought, o.Target)
	case content.SpendRemit:
		return running && a.Heirs() > 0
	case content.SpendEase:
		return running && a.refusals > 0
	case content.SpendGate:
		return stage == StageGate && !gate.Forced &&
			!slices.ContainsFunc(gate.opts, func(g content.GateOption) bool { return g.ID == o.Target })
	case content.SpendPotion:
		return stage == StagePotion
	case content.SpendBridge: // hastens the rebirth Offer, which the Realm must be making (ADR 0022)
		return stage == StageAfterlife && a.status == Running && a.hasten == "" && a.realm.Rebirth.Holds(a.env())
	case content.SpendGuide: // hastens the Realm's Offer to the target, whose condition must hold
		return stage == StageAfterlife && a.status == Running && a.hasten == "" &&
			slices.ContainsFunc(a.realm.Moves, func(m content.Move) bool {
				return m.To == o.Target && m.Kind == content.MoveOffer && m.Holds(a.env())
			})
	case content.SpendRank:
		return stage == StageAfterlife && a.status == Running && a.role != nil && !a.role.Top(a.rank)
	case content.SpendBribe, content.SpendRite:
		// Not offered when its stat is already at the end it would push towards (2026-12-01 playtest: five billion
		// paid at the lotus pond for merit +0, merit having stood at 100 for years).
		if v, ok := a.stats[o.Stat]; ok && (o.Delta > 0 && v >= 100 || o.Delta < 0 && v <= 0) {
			return false
		}
		return stage == StageAfterlife && (a.status == Running || a.status == Deciding)
	default:
		return stage == StageAfterlife && (a.status == Running || a.status == Deciding)
	}
}

func (s *Soul) spendAfterlifeMoney(action string) ([]Entry, error) {
	year, id, ok := parseAfterlifeSpend(action)
	a := s.after
	if !ok || a == nil || a.cosmo.Money == nil || a.year != year {
		return nil, fmt.Errorf("invalid or stale Afterlife spending quote %q", action)
	}
	opts := a.cosmo.Money.Spending
	i := slices.IndexFunc(opts, func(o content.AfterlifeSpend) bool { return o.ID == id })
	if i < 0 || !a.canSpend(opts[i], s.stage, s.gate) {
		return nil, fmt.Errorf("Afterlife spending option %q is unavailable", id)
	}
	o := opts[i]
	if a.money < o.Price {
		return nil, fmt.Errorf("insufficient Afterlife Money for %q", id)
	}

	a.money -= o.Price
	if a.spent == nil {
		a.spent = make(map[string]bool)
	}
	a.spent[id] = true
	if o.Kind == content.SpendBribe || o.Kind == content.SpendPotion || o.Kind == content.SpendStay || o.Kind == content.SpendEase {
		a.deeds = append(a.deeds, Deed{Kind: "bribery", EventID: id, Year: a.MortalYear(), Age: a.year})
	}
	e := Entry{EventID: id, Title: o.Title, Text: o.RefusedText, AfterlifeMoneyChange: -o.Price}
	if a.rng.IntN(100) >= o.Chance {
		return []Entry{e}, nil
	}
	e.Text = o.Text
	switch o.Kind {
	case content.SpendBribe, content.SpendRite:
		before := a.stats[o.Stat]
		a.apply(o.Stat, o.Delta)
		e.Effects = []Effect{{Stat: o.Stat, Delta: a.stats[o.Stat] - before}}
	case content.SpendBridge:
		a.hasten = offerRebirth
	case content.SpendStay:
		a.deferUntil = a.year + 1 + o.Delta // the Sentence that would come next year waits `delta` years
	case content.SpendCleanse:
		a.held = slices.DeleteFunc(a.held, func(id string) bool { return id == o.Target })
		s.imprints = slices.DeleteFunc(s.imprints, func(h HeldImprint) bool { return h.ID == o.Target })
	case content.SpendImprint:
		a.bought = append(a.bought, o.Target)
	case content.SpendRemit:
		a.remit(o.Delta)
	case content.SpendEase:
		a.refusals = max(0, a.refusals-o.Delta)
	case content.SpendGate:
		for _, g := range a.realm.Gate {
			if g.ID == o.Target { // content validation guarantees the target exists
				return append([]Entry{e}, s.takeGateOption(g)...), nil
			}
		}
	case content.SpendPotion:
		s.takeImprints()
	case content.SpendGuide:
		a.hasten = offerMove + o.Target
	case content.SpendRank:
		a.rank++
		y := Year{Entries: []Entry{e}}
		a.enterRank(&y, "rank_up")
		return y.Entries, nil
	}
	return []Entry{e}, nil
}
