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

func (l *Life) isSmallSale(b *ownedBusiness) bool {
	return b.Staff == 0 && b.Scale < l.bizRules().HireScale
}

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
	if h.Manage {
		for i := range l.investment.businesses {
			if b := &l.investment.businesses[i]; !b.Managed && !b.Dark && !l.farAway(b) {
				b.Managed = true
				e.Text += " " + l.bizLine([]string{r.Manager.Hired}, b.Title, 9)
			}
		}
		return
	}
	if h.Open != "" {
		def := l.businessDef(h.Open)
		why := ""
		switch {
		case l.c.Investment.PrivateBanned(l.terr.ID, l.money.Year):
			why = r.OpenBlocked.Banned
		case len(l.investment.businesses) >= r.MaxStakes:
			why = r.OpenBlocked.Full
		case def == nil || !def.Available(l.envAt(l.money.Year)) || l.businessIndex(def.ID) >= 0:
			why = r.OpenBlocked.Other
		default:
			l.addBusiness(l.openedBusiness(def, 0))
			return
		}
		if why != "" { // the card promised a business that does not open: the line says why
			e.Text += " " + why
		}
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
	proceeds, _ := l.liquidation(b)
	if h.Sell {
		proceeds = b.Value * l.saleRate(b)
		if l.isSmallSale(b) {
			e.Text += " " + strings.ReplaceAll(r.SmallSaleText, "{title}", strings.ToLower(b.Title))
		}
	}
	e.MoneyChange += proceeds
	l.closeBusiness(target, proceeds)
}
