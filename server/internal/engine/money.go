package engine

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"cestlavie/server/content"
	"cestlavie/server/internal/fmath"
)

// Money is the economic snapshot of a Life. Amounts are in constant international dollars.
type Money struct {
	Year            int     `json:"year"`
	NetWorth        float64 `json:"net_worth"`
	YearlyIncome    float64 `json:"yearly_income"`
	IncomeRank      int     `json:"income_rank"`
	LastYearChange  float64 `json:"last_year_change"`
	Savings         float64 `json:"savings"`
	Debt            float64 `json:"debt,omitempty"`
	Budget          Budget  `json:"budget"`
	HouseholdIncome bool    `json:"household_income,omitempty"`
	// PartnerIncome is the part of YearlyIncome the spouse earns (ADR 0023); the income rank stays the Life's own.
	PartnerIncome    float64 `json:"partner_income,omitempty"`
	BelowSubsistence bool    `json:"below_subsistence,omitempty"`
	CurrencyID       string  `json:"currency_id"`
	CurrencyUnit     string  `json:"currency_unit"`
	CurrencySymbol   string  `json:"currency_symbol"`
	NominalFactor    float64 `json:"nominal_factor"`

	// LivesWithParents: the Life has no money of its own yet, so its net worth is not shown and the household's
	// is the family situation (ADR 0011). HouseholdNetWorth is the household's wealth while the Life is at home.
	LivesWithParents  bool    `json:"lives_with_parents,omitempty"`
	HouseholdNetWorth float64 `json:"household_net_worth,omitempty"`
}

// Budget estimates annual spending and the surplus or withdrawal in constant international dollars.
type Budget struct {
	Food        float64 `json:"food"`
	Housing     float64 `json:"housing"`
	Transport   float64 `json:"transport"`
	Health      float64 `json:"health"`
	Other       float64 `json:"other"`
	Savings     float64 `json:"savings"`
	DebtPayment float64 `json:"debt_payment,omitempty"`
}

// CurrencyConversion shows the opening balance on both sides of a change of unit.
// Both nominal amounts use the same year's price level.
type CurrencyConversion struct {
	From                string              `json:"from"`
	To                  string              `json:"to"`
	Rate                float64             `json:"rate"`
	RealNetWorth        float64             `json:"real_net_worth"`
	OldNominal          float64             `json:"old_nominal"`
	NewNominal          float64             `json:"new_nominal"`
	SavingsDepositQuote *NominalConversion  `json:"savings_deposit_quote,omitempty"`
	HoldingQuotes       []NominalConversion `json:"holding_quotes,omitempty"`
}

// NominalConversion quotes what the same opening funds would buy at a holding-specific exchange rate.
type NominalConversion struct {
	Holding    string                     `json:"holding"`
	OldNominal float64                    `json:"old_nominal"`
	NewNominal float64                    `json:"new_nominal"`
	Bands      []content.CurrencyRateBand `json:"bands"`
}

// The World data supplies mean income (GDP per person) and income Gini. Estimate the
// Territory-year's distributions with a log-normal income curve and a broader net-worth curve.
type moneyMarket struct {
	medianIncome float64
	incomeSpread float64
}

type yearlyEconomy struct {
	gdp, gini, unrest float64
}

func economyAt(terr *content.Territory, year int, line worldLine) yearlyEconomy {
	y := terr.At(year)
	e := yearlyEconomy{gdp: y.GDP, gini: y.Gini}
	for _, s := range line.activeAt(year, terr.ID) {
		e.gdp *= s.Mod(content.ModGDP, 1)
		e.gini += s.Mod(content.ModGini, 0)
		e.unrest += s.Mod(content.ModUnrest, 0)
	}
	e.gini = max(0, min(0.95, e.gini))
	e.unrest = min(1, e.unrest)
	return e
}

func (e yearlyEconomy) market() moneyMarket {
	sigma := math.Sqrt2 * fmath.Erfinv(e.gini)
	return moneyMarket{medianIncome: e.gdp * fmath.Exp(-sigma*sigma/2), incomeSpread: max(0.01, sigma)}
}

const (
	wealthMedianYears = 2
	adultAge          = 18
)

func birthIncomeRank(fifth int) int { return 20*fifth - 10 }

func (m moneyMarket) incomeAtRank(rank int) float64 {
	if rank == 50 {
		return m.medianIncome
	}
	return m.medianIncome * fmath.Exp(m.incomeSpread*math.Sqrt2*fmath.Erfinv(float64(rank)/50-1))
}

func (m moneyMarket) wealthAtRank(rank float64) float64 {
	return m.medianIncome * wealthMedianYears * fmath.Exp(2*m.incomeSpread*math.Sqrt2*fmath.Erfinv(2*rank-1))
}

func (m moneyMarket) wealthRank(netWorth float64) int {
	if netWorth <= 0 {
		return 0
	}
	z := fmath.Log(netWorth/(m.medianIncome*wealthMedianYears)) / (2 * m.incomeSpread * math.Sqrt2)
	return int(math.Round(50 * (1 + fmath.Erf(z))))
}

// Money returns the same economic snapshot as the latest Life Year, including any choice made in it.
func (l *Life) Money() Money { return l.money }

func (l *Life) openMoneyYear() {
	if l.money.Year == l.year {
		return
	}
	l.money.Year = l.year
	l.moneyOpening = l.money.NetWorth
	l.setMoneyMarket(l.year)
	l.money.HouseholdIncome = l.atHome()
	l.money.IncomeRank = 50
	if l.money.HouseholdIncome {
		l.money.IncomeRank = birthIncomeRank(l.origin.IncomeFifth)
	}
	l.money.YearlyIncome = l.market.incomeAtRank(l.money.IncomeRank)
	if pay := l.officePay(); pay > 0 { // an Office's pay replaces the Occupation's (ADR 0017)
		l.money.YearlyIncome *= pay
		l.payIn(pay, true)
	} else if job := l.work.job; job != nil {
		pay := job.Ranks[l.work.rank].Income * (0.9 + float64(l.skills[job.Skill])/500)
		if l.work.partTime {
			pay *= l.c.Life.LateLife.Retirement.PartTimeShare
		}
		l.money.YearlyIncome *= pay
		l.payIn(pay, job.Insured())
	} else if l.work.retired {
		l.money.YearlyIncome *= l.pensionShare(l.year) // social insurance (ADR 0034)
	}
	if fx := l.imprintFx.income; fx != 0 && !l.money.HouseholdIncome { // an Imprint's pull on the Life's own pay (ADR 0030)
		l.money.YearlyIncome *= max(0.1, 1+float64(fx)/100)
	}
	if l.work.job != nil || l.work.retired || l.office.held() {
		l.updateIncomeRank()
	}
	l.money.PartnerIncome = 0
	if !l.money.HouseholdIncome { // the shared purse of a marriage (ADR 0023)
		l.money.PartnerIncome = l.spousePay()
		l.money.YearlyIncome += l.money.PartnerIncome
	}
	l.openDisaster()
	l.money.LastYearChange, l.money.Budget, l.money.BelowSubsistence = 0, Budget{}, false
}

func (l *Life) setMoneyMarket(year int) {
	y := l.terr.At(year)
	l.economy = economyAt(l.terr, year, l.worldLine)
	l.market = l.economy.market()
	l.syncWealth()
	l.money.CurrencyID, l.money.CurrencyUnit, l.money.CurrencySymbol = y.Currency.ID, y.Currency.Unit, y.Currency.Symbol
	l.money.NominalFactor = y.NominalIndex
	if units := l.c.Life.NominalUnits2010[l.terr.ID]; units > 0 {
		l.money.NominalFactor *= units
	}
}

func (l *Life) updateIncomeRank() {
	z := fmath.Log(max(0, l.money.YearlyIncome-l.money.PartnerIncome)/l.market.medianIncome) / (l.market.incomeSpread * math.Sqrt2)
	l.money.IncomeRank = int(math.Round(50 * (1 + fmath.Erf(z))))
}

func (l *Life) changeMoney(amount float64) {
	if amount < 0 && l.atHome() {
		// A child cannot go into debt: what its own cash cannot cover falls on the household.
		if over := -amount - max(0, l.money.Savings); over > 0 {
			l.payFromHousehold(over)
			amount += over
		}
	}
	l.money.NetWorth += amount
	// Spending beyond the cash on hand creates a payable. A payable joins the
	// existing loan if there is one, or comes due next year without interest.
	if cash := l.money.NetWorth + l.money.Debt - l.investment.value; cash < 0 {
		if cash > -1e-8 {
			l.money.NetWorth = l.investment.value - l.money.Debt // arithmetic residue after exhausting cash
		} else {
			if l.money.Debt == 0 {
				l.loan.due = l.year + 1
				l.loan.source, l.loan.capFactor = "", 0 // a payable: spending beyond the cash on hand
			}
			l.money.Debt = l.investment.value - l.money.NetWorth
		}
	}
	l.money.LastYearChange = l.money.NetWorth - l.moneyOpening
	l.money.Savings = l.money.NetWorth + l.money.Debt - l.investment.value
	l.syncWealth()
}

func (l *Life) conversionEntry() (Entry, bool) {
	change := l.terr.At(l.year).CurrencyChange
	if !l.started || change == nil {
		return Entry{}, false
	}
	oldCurrency := l.terr.At(l.year - 1).Currency
	newNominal := l.moneyOpening * l.money.NominalFactor
	conversion := &CurrencyConversion{
		From: change.From, To: change.To, Rate: change.Rate, RealNetWorth: l.moneyOpening,
		OldNominal: newNominal * change.Rate, NewNominal: newNominal,
	}
	// "0,8 đồng giải phóng cũ ăn 1 đồng Việt Nam mới" read awkwardly (playtest 2026-12-01).
	text := fmt.Sprintf("Đợt đổi tiền: cứ %s %s cũ thì đổi được 1 %s mới.",
		viNumber(change.Rate), oldCurrency.Unit, l.money.CurrencyUnit)
	oldSavings := l.money.Savings * l.money.NominalFactor * change.Rate
	for _, holding := range change.HoldingRates {
		quote := holdingQuote(holding, oldSavings)
		conversion.HoldingQuotes = append(conversion.HoldingQuotes, quote)
		switch holding.Holding {
		case "savings_deposit":
			conversion.SavingsDepositQuote = &quote
			text += " Tiền gửi tiết kiệm cá nhân được đổi theo tỷ lệ riêng cho từng mức."
		case "cooperative_and_collective_farm_deposit":
			if len(holding.Bands) == 1 {
				rate := viNumber(holding.Bands[0].Rate)
				text += fmt.Sprintf(" Với tiền gửi của hợp tác xã và nông trang tập thể, %s %s cũ đổi được 1 %s mới.",
					rate, oldCurrency.Unit, l.money.CurrencyUnit)
			} else {
				text += " Tiền gửi của hợp tác xã và nông trang tập thể được đổi theo tỷ lệ riêng cho từng mức."
			}
		}
	}
	return Entry{
		EventID: "currency_conversion", Title: "Đổi tiền", Text: text,
		Conversion: conversion,
	}, true
}

// viNumber writes a rate the Vietnamese way: dot thousands separators and a
// decimal comma (3.000.000, 0,715).
func viNumber(f float64) string {
	s := strconv.FormatFloat(f, 'f', -1, 64)
	whole, frac, hasFrac := strings.Cut(s, ".")
	var b strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	if hasFrac {
		b.WriteByte(',')
		b.WriteString(frac)
	}
	return b.String()
}

func holdingQuote(holding content.CurrencyHoldingRate, oldNominal float64) NominalConversion {
	quote := NominalConversion{Holding: holding.Holding, OldNominal: oldNominal, Bands: holding.Bands}
	var converted float64
	for _, band := range holding.Bands {
		upper := oldNominal
		if band.UpTo != nil {
			upper = min(upper, *band.UpTo)
		}
		quote.NewNominal += (upper - converted) / band.Rate
		converted = upper
		if converted == oldNominal {
			break
		}
	}
	return quote
}

const (
	ownHomeAsset         = "house" // the asset that is the Life's own home
	ownedHousingKept     = 0.25    // the share of the housing budget an owner still pays (repairs, utilities)
	retiredTransportKept = 0.5     // the share of the transport budget a retiree still spends
	spendAboveFloor      = 0.75    // the share of each unit of income above the subsistence floor that is spent
)

func (l *Life) settleBudget() (entry Entry, short bool) {
	income := l.money.YearlyIncome
	home, savings, payment := l.atHome(), l.money.Savings, 0.0
	if home { // the household settles its own year; the child's money is left alone
		savings = l.household.wealth
	} else {
		payment = l.workOffDebt(max(0, income))
	}
	// A Life that owns its home (away from the parents) pays only the upkeep of the housing share, and a retiree
	// no longer commutes: both lower what the year costs, and the subsistence floor with it.
	housingKept, transportKept := 1.0, 1.0
	if !home && l.ownsAsset(ownHomeAsset) {
		housingKept = ownedHousingKept
	}
	if l.work.retired {
		transportKept = retiredTransportKept
	}
	needs := func(spend float64) (food, other, housing, transport float64) {
		// Food takes a larger share of smaller budgets. Split the remainder among other needs.
		foodShare := min(0.75, max(0.12, 0.28*l.market.medianIncome/max(0, income)))
		food = spend * foodShare
		other = spend - food
		return food, other, 0.45 * other * housingKept, 0.15 * other * transportKept
	}
	net := func(spend float64) float64 {
		_, other, housing, transport := needs(spend)
		return spend - (0.45*other - housing) - (0.15*other - transport)
	}
	floor := net(0.55 * l.market.medianIncome)
	// Spending grows slower than income above the floor (spendAboveFloor of each extra unit, at most 94% of income), so
	// a better-paid Life saves a larger share: a colonel can put money aside for a bid, a founder for a business.
	base := 0.55 * l.market.medianIncome
	gross := max(base, min(0.94*income, base+spendAboveFloor*(income-base)))
	spend := max(0, min(income-payment+savings, net(gross)))
	food, other, housing, transport := needs(gross)
	if gross > 0 && spend < net(gross) { // short of money: every line shrinks alike
		k := spend / net(gross)
		food, other, housing, transport = food*k, other*k, housing*k, transport*k
	}
	l.money.Budget = Budget{Food: food, Housing: housing, Transport: transport,
		Health: 0.15 * other, Other: 0.25 * other, Savings: income - spend - payment, DebtPayment: payment}
	if home {
		l.household.wealth = max(0, l.household.wealth+income-spend)
		l.syncWealth()
	} else {
		l.changeMoney(income - spend)
	}
	l.money.BelowSubsistence = spend < floor
	if !l.money.BelowSubsistence {
		return Entry{}, false
	}
	l.apply(content.StatHealth, -2)
	l.apply(content.StatHappiness, -2)
	return Entry{EventID: "subsistence", Text: "Bạn phải cắt bớt cả những khoản thiết yếu.",
		Effects: []Effect{{Stat: content.StatHealth, Delta: -2}, {Stat: content.StatHappiness, Delta: -2}}}, true
}
