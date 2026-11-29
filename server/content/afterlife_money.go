package content

import (
	"fmt"
	"slices"
	"strings"
)

const (
	SpendBribe  = "bribe"
	SpendBridge = "bridge"
	SpendGate   = "gate"
	SpendPotion = "potion"
	SpendGuide  = "guide"
	SpendRank   = "rank"
	SpendRite   = "rite"
)

// AfterlifeCurrency defines a Cosmology's balance and income in its own units.
type AfterlifeCurrency struct {
	ID                string           `yaml:"id"` // Cosmology id
	Name              string           `yaml:"name"`
	Issuer            string           `yaml:"issuer"`
	Denominations     []int64          `yaml:"denominations"`
	FuneralEndowment  int64            `yaml:"funeral_endowment"`   // per median-income year in the estate
	OfferingPerWealth int64            `yaml:"offering_per_wealth"` // per living descendant per year
	RolePay           int64            `yaml:"role_pay"`            // per rank level per year
	PursuitPay        int64            `yaml:"pursuit_pay"`         // per year the Soul practices a Pursuit
	Spending          []AfterlifeSpend `yaml:"spending"`
}

// AfterlifeSpend is a priced attempt, taken once per Afterlife.
type AfterlifeSpend struct {
	ID          string   `yaml:"id"`
	Status      string   `yaml:"status"`
	Sensitive   bool     `yaml:"sensitive"` // reviewed 100% by a human, like other cards
	Scene       []string `yaml:"scene"`
	Title       string   `yaml:"title"`
	Realm       string   `yaml:"realm"`
	Kind        string   `yaml:"kind"`
	Target      string   `yaml:"target"`
	Price       int64    `yaml:"price"`
	Chance      int      `yaml:"chance"`
	Stat        string   `yaml:"stat"`
	Delta       int      `yaml:"delta"`
	Text        string   `yaml:"text"`
	RefusedText string   `yaml:"refused_text"`
}

func (b *Bundle) checkMoney(a *Afterlife, m *AfterlifeCurrency, bad func(error)) {
	c := a.Cosmology(m.ID)
	if c == nil || c.Money != nil || m.ID == "islam" {
		bad(fmt.Errorf("money %q must name a unique Cosmology with a currency", m.ID))
		return
	}
	c.Money = m
	if m.Name == "" || len(m.Denominations) == 0 || len(m.Spending) == 0 ||
		m.FuneralEndowment <= 0 || m.OfferingPerWealth <= 0 || m.RolePay <= 0 || m.PursuitPay <= 0 {
		bad(fmt.Errorf("money %q needs a name, denominations, positive income rates and spending options", m.ID))
	}
	var last int64
	for _, d := range m.Denominations {
		if d <= last {
			bad(fmt.Errorf("money %q denominations must be positive and strictly increasing", m.ID))
			break
		}
		last = d
	}
	seen := map[string]bool{}
	for _, o := range m.Spending {
		f := func(message string) { bad(fmt.Errorf("spending option %q: %s", o.ID, message)) }
		if o.ID == "" || strings.Contains(o.ID, ":") || seen[o.ID] {
			f("needs a unique id without ':'")
		}
		seen[o.ID] = true
		if !ValidStatus(o.Status) || o.Title == "" || o.Text == "" || o.RefusedText == "" {
			f("needs a valid status, title and text for both outcomes")
		}
		if len(o.Scene) == 0 {
			f("needs scene tags")
		}
		for _, err := range b.checkSceneTags(fmt.Sprintf("spending option %q", o.ID), o.Scene) {
			bad(err)
		}
		if o.Price <= 0 || o.Chance < 1 || o.Chance > 99 {
			f("needs a positive price and a chance within [1,99]")
		}
		r := a.Realm(o.Realm)
		if (r == nil || r.Cosmology != m.ID) && (o.Realm != "" || (o.Kind != SpendRank && o.Kind != SpendPotion)) {
			f("needs a Realm of its own Cosmology")
			continue
		}
		switch o.Kind {
		case SpendGuide:
			// A guide hastens the Realm's Offer to its target (ADR 0022): it never opens a route of its own.
			if !slices.ContainsFunc(r.Moves, func(mv Move) bool { return mv.To == o.Target && mv.Kind == MoveOffer }) {
				f("target must be a Realm this Realm makes an Offer to")
			}
		case SpendGate:
			if !slices.ContainsFunc(r.Gate, func(g GateOption) bool { return g.ID == o.Target && g.When != "" }) {
				f("target must be a conditional Rebirth Gate option in this Realm")
			}
		case SpendPotion:
			if c.Potion == nil {
				f("requires a memory potion in this Cosmology")
			}
		case SpendBribe, SpendRite:
			if o.Delta == 0 || !slices.Contains(c.StatIDs(), o.Stat) || o.Stat == c.DepthStat {
				f("needs a nonzero change to a Cosmology stat")
			}
		case SpendBridge, SpendRank:
		default:
			f("unknown spending kind")
		}
	}
}
