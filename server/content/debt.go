package content

import (
	"slices"
	"strings"
)

// Debt specifies the lenders and the consequences of debt choices in a Life.
type Debt struct {
	Why       string     `yaml:"why"`
	Decline   DebtAnswer `yaml:"decline"`
	Repay     DebtAnswer `yaml:"repay"`
	Lenders   []Lender   `yaml:"lenders"`
	Defaults  []Default  `yaml:"defaults"`
	Term      int        `yaml:"term"`       // years until repayment
	Principal float64    `yaml:"principal"`  // years of median income
	WorkShare float64    `yaml:"work_share"` // share of income used to work off defaulted debt
}

const (
	DebtOfferID   = "loan_offer"
	DebtDueID     = "loan_due"
	DarkCreditors = "dark_creditors"
)

type DebtAnswer struct {
	Label string `yaml:"label"`
	Text  string `yaml:"text"`
}

// Lender offers a loan in the inclusive range Years, at annual interest Rate.
type Lender struct {
	ID    string  `yaml:"id"`
	Name  string  `yaml:"name"`
	Text  string  `yaml:"text"`
	Years [2]int  `yaml:"years"`
	Rate  float64 `yaml:"rate"`
}

type Default struct {
	DebtAnswer `yaml:",inline"`
	ID         string          `yaml:"id"`
	PayShare   float64         `yaml:"pay_share"` // fraction of the debt collected immediately, from available funds
	Collection *DebtCollection `yaml:"collection"`
	Effects    map[string]int  `yaml:"effects"`
}

// DebtCollection sets the terms of the debt that changes hands.
type DebtCollection struct {
	Rate float64 `yaml:"rate"`
	Text string  `yaml:"text"`
}

func checkDebt(d *Debt, bad func(string, ...any)) {
	if d.Term < 1 || !positiveFinite(d.Principal) || !(0 < d.WorkShare && d.WorkShare <= 1) ||
		d.Why == "" || strings.Contains(d.Why, "\n") ||
		d.Decline.Label == "" || d.Decline.Text == "" || d.Repay.Label == "" || d.Repay.Text == "" {
		bad("debt needs a term, principal, work share and complete explanation, decline and repayment text")
	}
	lenders := make(map[string]bool, len(d.Lenders))
	for _, l := range d.Lenders {
		if l.ID == "" || strings.Contains(l.ID, ":") || lenders[l.ID] || l.Name == "" || l.Text == "" ||
			l.Years[0] > l.Years[1] || !(0 <= l.Rate && l.Rate <= 1) {
			bad("debt has an invalid or duplicate lender %q", l.ID)
		}
		lenders[l.ID] = true
	}
	if len(lenders) == 0 {
		bad("debt needs at least one lender")
	}
	required := []string{"seizure", "flight", "work", DarkCreditors, "prison"}
	seen := make(map[string]bool, len(required))
	for _, option := range d.Defaults {
		if !slices.Contains(required, option.ID) || seen[option.ID] || option.Label == "" ||
			option.Text == "" || !(0 <= option.PayShare && option.PayShare <= 1) {
			bad("debt has an invalid or duplicate default option %q", option.ID)
		}
		seen[option.ID] = true
		if option.ID == DarkCreditors {
			c := option.Collection
			if c == nil || !(0 < c.Rate && c.Rate <= 1) || c.Text == "" || option.PayShare >= 1 {
				bad("debt option %q needs collection terms and must leave part of the debt outstanding", option.ID)
			}
		} else if option.Collection != nil {
			bad("debt option %q cannot specify collection terms", option.ID)
		}
		for stat := range option.Effects {
			if !validStat(stat) {
				bad("debt option %q: unknown stat %q", option.ID, stat)
			}
		}
	}
	for _, id := range required {
		if !seen[id] {
			bad("debt is missing the default option %q", id)
		}
	}
}
