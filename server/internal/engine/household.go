package engine

import (
	"strings"

	"cestlavie/server/content"
)

// household is the family's money (ADR 0011). A child owns none of it: the household's wealth only shapes
// the child's Wealth and is shown as the family situation. The Life's own Money starts from its own work,
// the gift on leaving home, an inheritance or an event card.
type household struct {
	wealth float64 // constant international dollars; never negative
}

func (l *Life) leaveAge() int { return l.c.Life.Household.LeaveAge }

// atHome reports whether the Life is still part of its parents' household.
func (l *Life) atHome() bool { return l.Age() < l.leaveAge() }

// ownsNothing reports whether the Life has no money, loan or holding of its own yet.
func (l *Life) ownsNothing() bool {
	return l.money.NetWorth == 0 && l.money.Debt == 0 && l.investment.value == 0 && l.work.job == nil
}

// wealthRankAt is the Wealth of the Life in a market: the percentile of its own Money, plus the
// household's wealth while it is still at home, so a child's Wealth follows the family's standing.
func (l *Life) wealthRankAt(m moneyMarket, age int) int {
	worth := l.money.NetWorth
	if age < l.leaveAge() {
		worth += l.household.wealth
	}
	return m.wealthRank(worth)
}

// syncWealth refreshes everything derived from the own and household balances.
func (l *Life) syncWealth() {
	l.stats.Wealth = l.wealthRankAt(l.market, l.Age())
	l.money.LivesWithParents = l.atHome() && l.ownsNothing()
	l.money.HouseholdNetWorth = 0
	if l.atHome() {
		l.money.HouseholdNetWorth = l.household.wealth
	}
}

// payFromHousehold charges the household for what a child cannot pay from its own money.
func (l *Life) payFromHousehold(amount float64) {
	l.household.wealth = max(0, l.household.wealth-amount)
}

// spendCash is the money a spend draws on: the household's wealth for a spend asked of the parents while the Life
// lives at home, the Life's own savings otherwise.
func (l *Life) spendCash(def content.Spend) float64 {
	if def.Household && l.atHome() {
		return l.household.wealth
	}
	return l.money.Savings
}

// leaveHome gives the Life its gift from the family on the day it leaves the household.
func (l *Life) leaveHome() (Entry, bool) {
	h := l.c.Life.Household
	if l.Age() != h.LeaveAge {
		return Entry{}, false
	}
	amount := h.LeaveHomeGift[l.origin.IncomeFifth-1] * l.market.medianIncome
	if h.LeaveHomeShare > 0 { // a family gives what it has, not what its income fifth suggests
		amount = min(amount, h.LeaveHomeShare*max(0, l.household.wealth))
	}
	if amount <= 0 {
		return Entry{}, false
	}
	l.household.wealth -= amount
	l.changeMoney(amount)
	return Entry{EventID: "leave_home_gift", Text: h.GiftText, MoneyChange: amount, Kind: KindSystem, Tone: content.ToneGood}, true
}

// inheritFrom shares out part of the household's wealth when a parent dies; the Life takes its part
// among its living siblings.
func (l *Life) inheritFrom(parent Figure) (Entry, bool) {
	h := l.c.Life.Household
	if parent.Role != content.RoleMother && parent.Role != content.RoleFather || h.InheritShare <= 0 || l.household.wealth <= 0 {
		return Entry{}, false
	}
	heirs := 1
	for _, f := range l.figures {
		if f.Alive && f.Role == content.RoleSibling {
			heirs++
		}
	}
	estate := l.household.wealth * h.InheritShare
	l.household.wealth -= estate
	share := estate / float64(heirs)
	l.changeMoney(share)
	return Entry{EventID: "household_inheritance", Text: strings.ReplaceAll(h.InheritText, "{name}", parent.Name),
		MoneyChange: share, Kind: KindSystem, Tone: content.ToneGood}, true
}
