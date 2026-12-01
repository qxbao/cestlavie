package content

import (
	"slices"
	"strings"

	"github.com/expr-lang/expr/vm"
)

// Debt specifies the lenders and the consequences of debt choices in a Life.
type Debt struct {
	Why     string     `yaml:"why"`
	Decline DebtAnswer `yaml:"decline"`
	Repay   DebtAnswer `yaml:"repay"`
	// Extend (optional): pay what the Life has and ask for more time, once per loan (2026-12-01 playtest: a debt to
	// one's own family offered only seizure, flight, work, the dark creditors or prison).
	Extend    *DebtAnswer `yaml:"extend"`
	Lenders   []Lender    `yaml:"lenders"`
	Defaults  []Default   `yaml:"defaults"`
	Term      int         `yaml:"term"`       // years until repayment
	Principal float64     `yaml:"principal"`  // years of median income
	WorkShare float64     `yaml:"work_share"` // share of income used to work off defaulted debt
	// Credit caps what the Life can owe, Distress is what happens beyond the cap, Bankruptcy the way out where the
	// law of the Territory and year allows it (ADR 0013 decision 6). All three or none.
	Credit     *Credit     `yaml:"credit"`
	Distress   *Distress   `yaml:"distress"`
	Bankruptcy *Bankruptcy `yaml:"bankruptcy"`
}

// Credit caps the debt of a Life at IncomeYears of its yearly income plus AssetShare of what it owns, but never
// below Floor (all in years of the Territory-year's median income). A loan offer is cut down to what the cap
// leaves, and no offer is made below MinOffer.
type Credit struct {
	IncomeYears float64 `yaml:"income_years"`
	AssetShare  float64 `yaml:"asset_share"`
	Floor       float64 `yaml:"floor"`
	MinOffer    float64 `yaml:"min_offer"`
}

// Distress is the ladder a Life climbs while its debt stays past the cap and beyond its cash: a year of cutting
// back, then the sale of assets, then garnishment of the income from the GarnishAfter-th year, and from the
// BankruptAfter-th year the debt card forces a way out (bankruptcy where the law allows it).
type Distress struct {
	CutBack        DistressLine   `yaml:"cut_back"`
	SaleDiscount   float64        `yaml:"sale_discount"` // an asset sold under pressure fetches this share of its value
	SaleText       string         `yaml:"sale_text"`     // {asset}
	GarnishAfter   int            `yaml:"garnish_after"`
	GarnishShare   float64        `yaml:"garnish_share"` // of the income, every year while past the cap
	GarnishText    string         `yaml:"garnish_text"`
	GarnishEffects map[string]int `yaml:"garnish_effects"`
	BankruptAfter  int            `yaml:"bankrupt_after"`
	// SourceText and PayableText say where a debt came from on the card that comes due: {name} is the lender.
	SourceText  string `yaml:"source_text"`
	PayableText string `yaml:"payable_text"`
}

type DistressLine struct {
	Text    string         `yaml:"text"`
	Effects map[string]int `yaml:"effects"`
}

// Bankruptcy is the court route out of an unpayable debt: the Life's assets are taken, PayShare of its cash is
// kept for the creditors, the rest of the debt is written off and nobody lends to it for LockoutYears.
type Bankruptcy struct {
	Label        string          `yaml:"label"`
	Text         string          `yaml:"text"`
	PayShare     float64         `yaml:"pay_share"`
	LockoutYears int             `yaml:"lockout_years"`
	Effects      map[string]int  `yaml:"effects"`
	Laws         []BankruptcyLaw `yaml:"laws"`
}

// BankruptcyLaw is a span of years in which a personal bankruptcy law exists in some Territories (approximate).
type BankruptcyLaw struct {
	Territories []string `yaml:"territories"`
	From        int      `yaml:"from"`
	To          int      `yaml:"to"`
	Note        string   `yaml:"note"`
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
	// CapFactor scales the credit cap for this lender (0 = 1): the lender of last resort asks fewer questions.
	CapFactor float64 `yaml:"cap_factor"`
	// Secured marks a lender that finances against a pledge (an asset bought on credit, a business expanded on a
	// loan): of those open in the year the cheapest lends; the first open lender only when none is.
	Secured bool `yaml:"secured"`
	// When, if set, must also hold for the lender to come offering a loan (playtest 2026-12-01: a finance company
	// offered credit in the planned economy of 1970 North Vietnam).
	When    string `yaml:"when"`
	program *vm.Program
}

// Offers reports whether the lender comes offering a loan to a Life in env (its `when`; none means always).
func (l Lender) Offers(env Env) bool { return l.program == nil || holds(l.program, env) }

type Default struct {
	DebtAnswer `yaml:",inline"`
	ID         string  `yaml:"id"`
	PayShare   float64 `yaml:"pay_share"` // fraction of the debt collected immediately, from available funds
	// Seize takes every asset and business for the creditors before the cash (a seizure), as a bankruptcy does.
	Seize      bool            `yaml:"seize"`
	Collection *DebtCollection `yaml:"collection"`
	Effects    map[string]int  `yaml:"effects"`
	// Facts, Plan and Employment are the outcome hooks of a card (ADR 0012): the prison answer sets in_prison,
	// plans the release card and dismisses the Life from its job, like a sentence passed in court.
	Facts      *FactHook `yaml:"facts"`
	Plan       *PlanHook `yaml:"plan"`
	Employment string    `yaml:"employment"`
	// Karma writes a debt into the Karma Ledger (ADR 0028): running from the creditors is a debt left unpaid.
	Karma *KarmaHook `yaml:"karma"`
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
	for i := range d.Lenders {
		if l := &d.Lenders[i]; l.When != "" {
			p, err := compileCond(l.When)
			if err != nil {
				bad("debt lender %q: when: %v", l.ID, err)
			}
			l.program = p
		}
	}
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
