package content

import (
	"fmt"
	"slices"
	"strings"
)

// Late life (ADR 0013 decision 6): retirement, the will, and the end of debt. The cards are ordinary events
// (content/events/late_life.yml) that use the `retire` outcome hook and the facts below; this file holds the
// rates the engine applies.

// Fact ids the late-life engine reads or writes; facts.yml declares them (checked by checkLateLife).
const (
	FactWill     = "will"     // value fact: how the Life settled its estate (a value per LateLife.Will option)
	FactBankrupt = "bankrupt" // flag: the Life went through bankruptcy
	FactInCare   = "in_care"  // flag: the Life lives in a care home (the `in_care` condition)
	// FactCohabiting is an unmarried partner under the same roof, who can be the other parent of a child.
	FactCohabiting = "cohabiting"
)

// The values of the `retire` outcome hook.
const (
	RetireFull     = "retire"    // leaves work for good (the legal age, or earlier at a cost)
	RetireForced   = "forced"    // work ended by health, caregiving or the end of a contract
	RetirePartTime = "part_time" // keeps the job at a share of the pay
)

// LateLife is the `late_life` block of life.yml.
type LateLife struct {
	Retirement RetirementTerms `yaml:"retirement"`
	Will       WillTerms       `yaml:"will"`
}

// RetirementTerms are the rates of retiring before the legal age and of part-time work.
type RetirementTerms struct {
	// EarlyYears: early retirement opens this many years before the Territory's legal age (the `early_age` condition).
	EarlyYears int `yaml:"early_years"`
	// EarlyCut is the share of the pension lost for every year of retiring before the legal age, up to MaxCut.
	EarlyCut float64 `yaml:"early_cut"`
	MaxCut   float64 `yaml:"max_cut"`
	// ForcedCutShare is the part of that cut a forced retirement bears (health or caregiving is not a choice).
	ForcedCutShare float64 `yaml:"forced_cut_share"`
	// PartTimeShare is the share of the pay a part-time Life earns.
	PartTimeShare float64 `yaml:"part_time_share"`
	// PensionAfter is the line of the ledger when a Life retires on a reduced pension, {cut} the percent lost.
	CutText string `yaml:"cut_text"`
	// NoPensionText is the line of a Life that retires without a pension (too few years of social insurance, ADR
	// 0034): {years} the years it paid in, {min} the fewest that give one.
	NoPensionText string `yaml:"no_pension_text"`
}

// WillTerms are the ways of settling an estate. A will option sets aside shares of the estate; the rest is divided
// equally among the heirs, which is also the rule without a will.
type WillTerms struct {
	Options []WillOption `yaml:"options"`
	// ReceivedText is the ledger line for an heir: {name} and {pct}, the percent of the estate.
	ReceivedText string `yaml:"received_text"`
}

// WillOption is one way of making a will. The shares are of the whole estate: Spouse goes first to the living
// spouse, Favoured to the child the Life is closest to (the family home), Cause leaves the family (a good Deed).
type WillOption struct {
	ID        string  `yaml:"id"`
	Spouse    float64 `yaml:"spouse"`
	Favoured  float64 `yaml:"favoured"`
	Cause     float64 `yaml:"cause"`
	CauseText string  `yaml:"cause_text"`
}

// Option looks a will option up by id (nil if unknown).
func (w WillTerms) Option(id string) *WillOption {
	for i := range w.Options {
		if w.Options[i].ID == id {
			return &w.Options[i]
		}
	}
	return nil
}

// PensionCut is the share of the pension lost by retiring earlyBy years before the legal age.
func (t RetirementTerms) PensionCut(earlyBy int, forced bool) float64 {
	cut := min(t.MaxCut, t.EarlyCut*float64(max(0, earlyBy)))
	if forced {
		cut *= t.ForcedCutShare
	}
	return cut
}

func (b *Bundle) checkLateLife(add func(file string, err error)) {
	ll := &b.Life.LateLife
	bad := func(format string, a ...any) { add("life.yml", fmt.Errorf("late_life: "+format, a...)) }
	r := ll.Retirement
	if r.EarlyYears < 0 || r.EarlyYears > 15 || !(r.EarlyCut >= 0 && r.EarlyCut <= 1) || !(r.MaxCut >= 0 && r.MaxCut <= 1) ||
		!(r.ForcedCutShare >= 0 && r.ForcedCutShare <= 1) || !(r.PartTimeShare > 0 && r.PartTimeShare <= 1) {
		bad("retirement: early_years within [0,15]; early_cut, max_cut and forced_cut_share within [0,1]; part_time_share within (0,1]")
	}
	if !strings.Contains(r.NoPensionText, "{years}") || !strings.Contains(r.NoPensionText, "{min}") {
		bad("retirement.no_pension_text must contain {years} and {min}")
	}
	if r.EarlyCut > 0 && !strings.Contains(r.CutText, "{cut}") {
		bad("retirement.cut_text must contain {cut}")
	}
	for _, rule := range b.Retirement {
		if rule.Pension < 0 || rule.Pension > 1.5 {
			bad("retirement rule for %q has a pension outside [0,1.5]", rule.Polity)
		}
	}
	w := ll.Will
	if len(w.Options) > 0 && !(strings.Contains(w.ReceivedText, "{name}") && strings.Contains(w.ReceivedText, "{pct}")) {
		bad("will.received_text must contain {name} and {pct}")
	}
	f := b.Fact(FactWill)
	if len(w.Options) > 0 && f == nil {
		bad("facts.yml must declare the fact %q", FactWill)
	}
	seen := map[string]bool{}
	for _, o := range w.Options {
		if seen[o.ID] || o.ID == "" || !(o.Spouse >= 0 && o.Favoured >= 0 && o.Cause >= 0 && o.Spouse+o.Favoured+o.Cause <= 1) {
			bad("will option %q is duplicate, or its shares are negative or above the whole estate", o.ID)
		}
		if o.Cause > 0 && !strings.Contains(o.CauseText, "{pct}") {
			bad("will option %q leaves a share to a cause and needs cause_text with {pct}", o.ID)
		}
		seen[o.ID] = true
		if f != nil && f.Value(o.ID) == nil {
			bad("fact %q has no value %q", FactWill, o.ID)
		}
	}
	for _, id := range []string{FactBankrupt, FactInCare, FactInPrison, FactInService, FactCohabiting} { // the engine reads these

		if b.Fact(id) == nil {
			bad("facts.yml must declare the fact %q", id)
		}
	}
	if d := b.Life.Debt; d != nil {
		checkDebtEnd(b, d, bad)
	}
}

func checkDebtEnd(b *Bundle, d *Debt, bad func(string, ...any)) {
	c, ds, bk := d.Credit, d.Distress, d.Bankruptcy
	if c == nil && ds == nil && bk == nil {
		return
	}
	if c == nil || ds == nil || bk == nil {
		bad("debt.credit, debt.distress and debt.bankruptcy come together")
		return
	}
	if !positiveFinite(c.IncomeYears) || c.AssetShare < 0 || c.AssetShare > 1 || !positiveFinite(c.Floor) || !(c.MinOffer > 0 && c.MinOffer <= d.Principal) {
		bad("debt.credit: income_years and floor > 0, asset_share within [0,1], min_offer within (0, principal]")
	}
	for _, l := range d.Lenders {
		if l.CapFactor < 0 || l.CapFactor > 5 {
			bad("debt lender %q: cap_factor within [0,5]", l.ID)
		}
	}
	if ds.CutBack.Text == "" || ds.SaleText == "" || ds.GarnishText == "" || ds.SourceText == "" || ds.PayableText == "" ||
		!strings.Contains(ds.SaleText, "{asset}") || !strings.Contains(ds.SourceText, "{name}") ||
		!(ds.SaleDiscount > 0 && ds.SaleDiscount <= 1) || !(ds.GarnishShare > 0 && ds.GarnishShare <= 1) ||
		ds.GarnishAfter < 1 || ds.BankruptAfter < ds.GarnishAfter {
		bad("debt.distress: texts, sale_discount and garnish_share within (0,1], garnish_after >= 1, bankrupt_after >= garnish_after")
	}
	for _, effects := range []map[string]int{ds.CutBack.Effects, ds.GarnishEffects, bk.Effects} {
		for stat := range effects {
			if !validStat(stat) {
				bad("debt: unknown stat %q", stat)
			}
		}
	}
	if bk.Label == "" || bk.Text == "" || !(bk.PayShare >= 0 && bk.PayShare <= 1) || bk.LockoutYears < 1 || len(bk.Laws) == 0 {
		bad("debt.bankruptcy needs a label, text, pay_share within [0,1], lockout_years >= 1 and laws")
	}
	for _, law := range bk.Laws {
		if len(law.Territories) == 0 || law.From > law.To || law.Note == "" {
			bad("debt.bankruptcy law needs territories, from <= to and a note")
		}
		for _, t := range law.Territories {
			if b.World.Territory(t) == nil {
				bad("debt.bankruptcy: unknown Territory %q", t)
			}
		}
	}
}

// BankruptcyAllowed reports whether the law of the Territory in that year lets a Life declare bankruptcy.
func (d *Debt) BankruptcyAllowed(territory string, year int) bool {
	if d == nil || d.Bankruptcy == nil {
		return false
	}
	return slices.ContainsFunc(d.Bankruptcy.Laws, func(l BankruptcyLaw) bool {
		return l.From <= year && year <= l.To && slices.Contains(l.Territories, territory)
	})
}
