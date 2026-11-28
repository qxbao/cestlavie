package engine

import (
	"strings"

	"cestlavie/server/content"
)

// Arc extensions, part B (ADR 0013 decision 8): the hooks the emigration, Cơ nghiệp and work cards need that the
// engine did not have. Every number and line is content (business_rules in investment.yml).

// resumeRank remembers the step a Life fell back to when it lost a job above the lowest step: the next job taken in
// the same Occupation starts there instead of at the bottom.
type resumeRank struct {
	job  string
	rank int
}

// saleRate is the share of its value a sale of the business brings: a one-person shop of the first size has no
// buyer for the business itself and sells only its fittings and stock.
func (l *Life) saleRate(b *ownedBusiness) float64 {
	if l.isSmallSale(b) {
		return l.bizRules().SmallSaleRate
	}
	return l.bizRules().SellRate
}

func (l *Life) isSmallSale(b *ownedBusiness) bool { return b.Size <= 1 && b.Staff == 0 }

// searchWork opens the job board at the next step, like the "Tìm việc" action.
func (l *Life) searchWork() {
	if len(l.work.offers) == 0 && !l.work.retired && l.Age() >= adultAge {
		l.work.searching = true
	}
}

// hookBusiness applies a `business` hook: sell or close the weakest business, or take one over.
func (l *Life) hookBusiness(h *content.BusinessHook, e *Entry) {
	if h == nil {
		return
	}
	r := l.bizRules()
	if h.Open != "" {
		def := l.businessDef(h.Open)
		if def == nil || !def.Available(l.envAt(l.money.Year)) || len(l.investment.businesses) >= r.MaxStakes || l.businessIndex(def.ID) >= 0 ||
			l.c.Investment.PrivateBanned(l.terr.ID, l.money.Year) {
			return
		}
		l.addBusiness(l.openedBusiness(def, 0))
		return
	}
	target := -1
	for i := range l.investment.businesses {
		if target < 0 || l.investment.businesses[i].LastProfit < l.investment.businesses[target].LastProfit {
			target = i
		}
	}
	if target < 0 {
		return
	}
	b := &l.investment.businesses[target]
	rate := r.CloseRecovery
	if h.Sell {
		rate = l.saleRate(b)
		if l.isSmallSale(b) {
			e.Text += " " + strings.ReplaceAll(r.SmallSaleText, "{title}", strings.ToLower(b.Title))
		}
	}
	proceeds := b.Value * rate
	e.MoneyChange += proceeds
	l.closeBusiness(target, proceeds)
}
