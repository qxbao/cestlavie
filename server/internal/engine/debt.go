package engine

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"cestlavie/server/content"
)

const (
	declineLoan  = "money:decline"
	repayLoan    = "money:repay"
	borrowPrefix = "money:borrow:"
)

type loan struct {
	collection *content.DebtCollection
	due        int
	rate       float64
	working    bool
	nextOffer  int
}

func (l *Life) debtCard() *Decision {
	d := l.c.Life.Debt
	if d == nil || l.Age() < adultAge {
		return nil
	}
	if l.money.Debt > 0 {
		if l.loan.working || l.year < l.loan.due {
			return nil
		}
		ev := l.c.Event(content.DebtDueID)
		card := &Decision{EventID: ev.ID, Title: ev.Title, Text: ev.Text}
		if l.loan.collection != nil {
			card.Text = l.loan.collection.Text
		}
		if l.money.Savings >= l.money.Debt {
			card.Choices = append(card.Choices, ChoiceOption{ID: repayLoan, Label: d.Repay.Label, Risk: RiskLow})
		}
		for _, option := range d.Defaults {
			label := option.Label
			if option.Collection != nil {
				if l.loan.collection != nil {
					continue
				}
				label = interestLabel(label, option.Collection.Rate)
			}
			card.Choices = append(card.Choices, ChoiceOption{ID: "money:" + option.ID, Label: label, Risk: RiskHigh})
		}
		return card
	}
	if l.year < l.loan.nextOffer || l.Age() >= adultAge+d.Term && !l.money.BelowSubsistence {
		return nil
	}
	var choices []ChoiceOption
	for _, lender := range d.Lenders {
		if lenderInYear(lender, l.year) {
			risk := loanRisk(lender.Rate)
			choices = append(choices, ChoiceOption{ID: borrowPrefix + lender.ID, Risk: risk,
				Label: interestLabel("Vay tiền từ "+lender.Name, lender.Rate)})
		}
	}
	if len(choices) == 0 {
		return nil
	}
	l.loan.nextOffer = l.year + d.Term
	choices = append([]ChoiceOption{{ID: declineLoan, Label: d.Decline.Label, Risk: RiskLow}}, choices...)
	ev := l.c.Event(content.DebtOfferID)
	return &Decision{EventID: ev.ID, Title: ev.Title, Text: ev.Text, Choices: choices}
}

func interestLabel(label string, interest float64) string {
	rate := strconv.FormatFloat(interest*100, 'f', 2, 64)
	rate = strings.Replace(strings.TrimRight(strings.TrimRight(rate, "0"), "."), ".", ",", 1)
	return fmt.Sprintf("%s (lãi %s%% mỗi năm)", label, rate)
}

// loanRisk labels a loan by its interest: at 15% a year or more the debt is hard to repay.
func loanRisk(rate float64) string {
	if rate >= 0.15 {
		return RiskHigh
	}
	return RiskLow
}

// riskier returns the higher of two risk labels ("" counts as no risk).
func riskier(a, b string) string {
	order := []string{"", RiskLow, RiskMedium, RiskHigh, RiskReckless}
	if slices.Index(order, a) > slices.Index(order, b) {
		return a
	}
	return b
}

func lenderInYear(lender content.Lender, year int) bool {
	return lender.Years[0] <= year && year <= lender.Years[1]
}

func (l *Life) chooseDebt(id string) (Entry, error) {
	d := l.c.Life.Debt
	event := l.pendingDebt
	if event == content.DebtOfferID {
		if id == declineLoan {
			return Entry{EventID: event, Text: d.Decline.Text, Explanation: d.Why}, nil
		}
		lenderID, ok := strings.CutPrefix(id, borrowPrefix)
		if ok {
			for _, lender := range d.Lenders {
				if lender.ID == lenderID && lenderInYear(lender, l.year) {
					l.loan.due, l.loan.rate = l.year+d.Term, lender.Rate
					l.money.Debt = d.Principal * l.market.medianIncome
					l.changeMoney(0) // cash and liability increase by the same amount
					return Entry{EventID: event, Text: lender.Text, Explanation: d.Why}, nil
				}
			}
		}
	} else {
		if id == repayLoan && l.money.Savings >= l.money.Debt {
			l.money.Debt, l.loan.rate = 0, 0
			l.loan.collection = nil
			l.changeMoney(0) // cash and liability decrease by the same amount
			return Entry{EventID: event, Text: d.Repay.Text, Explanation: d.Why}, nil
		}
		for _, option := range d.Defaults {
			if id != "money:"+option.ID || option.Collection != nil && l.loan.collection != nil {
				continue
			}
			e := Entry{EventID: event, Text: option.Text, Explanation: d.Why}
			payment := min(l.money.Savings, option.PayShare*l.money.Debt)
			switch {
			case option.Collection != nil:
				l.money.Debt -= payment
				l.loan.collection = option.Collection
				l.loan.rate = option.Collection.Rate
				l.loan.due = l.year + 1
				l.changeMoney(0)
			case option.ID == "work":
				l.loan.rate, l.loan.collection = 0, nil
				l.loan.working = true
			default:
				l.loan.rate, l.loan.collection = 0, nil
				e.MoneyChange = l.money.Debt - payment
				l.money.Debt = 0
				l.changeMoney(e.MoneyChange)
			}
			for _, stat := range sortedKeys(option.Effects) {
				l.apply(stat, option.Effects[stat])
				e.Effects = append(e.Effects, Effect{Stat: stat, Delta: option.Effects[stat]})
			}
			return e, nil
		}
	}
	return Entry{}, fmt.Errorf("choice %q does not belong to card %q", id, event)
}

func (l *Life) accrueInterest() {
	if l.loan.rate > 0 {
		interest := l.money.Debt * l.loan.rate
		l.money.Debt += interest
		l.changeMoney(-interest)
	}
}

func (l *Life) workOffDebt(income float64) float64 {
	if !l.loan.working {
		return 0
	}
	payment := min(l.money.Debt, income*l.c.Life.Debt.WorkShare)
	l.money.Debt -= payment
	l.loan.working = l.money.Debt > 0
	return payment
}
