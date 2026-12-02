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
	extended   bool // the creditor already gave more time once
	nextOffer  int
	// The debt endgame (ADR 0013 decision 6): the cap factor of the lender the debt came from, the lender's name
	// ("" for a payable), the years in a row the debt has stood past the credit cap, and the year until which a
	// bankruptcy keeps every lender away.
	capFactor   float64
	source      string
	overYears   int
	lockedUntil int
}

// extendChoice pays what the Life has and puts the rest off by extendYears, once per loan.
const (
	extendChoice = "money:extend"
	extendYears  = 2
)

// bankruptChoice is the debt card's way out through the courts, where the law of the Territory and year has one.
const bankruptChoice = "money:bankrupt"

// newLoan is the loan state after borrowing from a lender, keeping what outlives a loan (the offer clock and a
// bankruptcy lockout).
func (l *Life) newLoan(lender *content.Lender, due int) loan {
	return loan{due: due, rate: lender.Rate, nextOffer: l.loan.nextOffer, lockedUntil: l.loan.lockedUntil,
		capFactor: max(1, lender.CapFactor), source: lender.Name}
}

// locked reports whether a bankruptcy still keeps lenders away.
func (l *Life) locked(year int) bool { return year < l.loan.lockedUntil }

// creditCap is the most the Life can owe: years of its income plus a share of what it owns, never below a floor.
func (l *Life) creditCap() float64 {
	c := l.c.Life.Debt.Credit
	median := l.market.medianIncome
	return max(c.Floor*median, c.IncomeYears*max(0, l.money.YearlyIncome)+c.AssetShare*l.investment.value)
}

// loanAmount is what a lender would lend now: the loan principal, cut down to what the credit cap leaves.
func (l *Life) loanAmount(lender content.Lender) float64 {
	d := l.c.Life.Debt
	amount := d.Principal * l.market.medianIncome
	if d.Credit != nil {
		amount = min(amount, l.creditCap()*max(1, lender.CapFactor)-l.money.Debt)
	}
	return amount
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
		if d.Distress != nil && l.loan.collection == nil { // a debt says where it came from
			text := d.Distress.PayableText
			if l.loan.source != "" {
				text = strings.ReplaceAll(d.Distress.SourceText, "{name}", l.loan.source)
			}
			card.Text += " " + text
		}
		if l.money.Savings >= l.money.Debt {
			card.Choices = append(card.Choices, ChoiceOption{ID: repayLoan, Label: d.Repay.Label, Risk: RiskLow})
		}
		if d.Extend != nil && l.canExtend() {
			card.Choices = append(card.Choices, ChoiceOption{ID: extendChoice, Label: d.Extend.Label, Risk: RiskMedium})
		}
		if l.canBankrupt() {
			card.Choices = append(card.Choices, ChoiceOption{ID: bankruptChoice, Label: d.Bankruptcy.Label, Risk: RiskHigh})
		}
		for _, option := range d.Defaults {
			label := option.Label
			if l.confinement() != "" && option.Facts != nil && len(option.Facts.Set) > 0 {
				continue // a Life already held cannot be sent to prison for its debt
			}
			if option.ID == "work" && d.Distress != nil && l.loan.overYears >= d.Distress.BankruptAfter {
				continue // the creditors ended the arrangement: offering it again brought the card back every year
			}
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
	// No lender comes to the barracks or the cell (playtest 2026-12-01: a conscript on service was offered a loan).
	if l.year < l.loan.nextOffer || l.locked(l.year) || l.confinement() != "" || l.Age() >= adultAge+d.Term && !l.money.BelowSubsistence {
		return nil
	}
	env := l.env()
	var choices []ChoiceOption
	for _, lender := range d.Lenders {
		if lenderInYear(lender, l.year) && lender.Offers(env) && (d.Credit == nil || l.loanAmount(lender) >= d.Credit.MinOffer*l.market.medianIncome) {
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
			// No "why": the agreed terms explain a loan taken, not one turned down (2026-12-02 playtest).
			return Entry{EventID: event, Text: d.Decline.Text}, nil
		}
		lenderID, ok := strings.CutPrefix(id, borrowPrefix)
		if ok {
			for _, lender := range d.Lenders {
				if lender.ID == lenderID && lenderInYear(lender, l.year) {
					amount := l.loanAmount(lender)
					if d.Credit != nil && (l.locked(l.year) || amount < d.Credit.MinOffer*l.market.medianIncome) {
						break
					}
					l.loan = l.newLoan(&lender, l.year+d.Term)
					l.loan.collection, l.loan.working = nil, false
					l.money.Debt = amount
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
		if id == extendChoice && d.Extend != nil && l.canExtend() {
			pay := max(0, min(l.money.Savings, l.money.Debt))
			l.money.Debt -= pay
			l.changeMoney(0) // cash and liability decrease by the same amount
			l.loan.extended, l.loan.due = true, l.year+extendYears
			return Entry{EventID: event, Text: d.Extend.Text, Explanation: d.Why}, nil
		}
		if id == bankruptChoice && l.canBankrupt() {
			return l.declareBankruptcy(event), nil
		}
		for _, option := range d.Defaults {
			if id != "money:"+option.ID || option.Collection != nil && l.loan.collection != nil {
				continue
			}
			e := Entry{EventID: event, Text: option.Text, Explanation: d.Why}
			if option.Seize { // the holdings go first (2026-11-30 playtest: a seizure took only the cash and wiped the rest)
				var assets, businesses []string
				for _, a := range l.investment.assets {
					assets = append(assets, a.def.ID)
				}
				for _, b := range l.investment.businesses {
					businesses = append(businesses, b.ID)
				}
				pay := min(l.money.Debt, l.loseHoldings(assets, businesses))
				l.money.Debt -= pay
				l.money.NetWorth += pay
				l.changeMoney(0)
			}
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
				written := l.money.Debt - payment
				l.money.Debt = 0
				l.changeMoney(written)
				// The chip shows the cash taken, not the debt written off: a positive "money" right after "your
				// money is taken" read as a gain (2026-12-03 playtest).
				e.MoneyChange = -payment
			}
			for _, stat := range sortedKeys(option.Effects) {
				l.apply(stat, option.Effects[stat])
				e.Effects = append(e.Effects, Effect{Stat: stat, Delta: option.Effects[stat]})
			}
			l.changeEmployment(option.Employment, &e)
			l.setFacts(option.Facts)
			l.schedule(option.Plan, l.year, "")
			l.hookKarma(option.Karma)
			return e, nil
		}
	}
	return Entry{}, fmt.Errorf("choice %q does not belong to card %q", id, event)
}

// canExtend reports whether the creditor may still give more time: once per loan, never to the dark creditors.
func (l *Life) canExtend() bool {
	return !l.loan.extended && l.loan.collection == nil && l.money.Savings < l.money.Debt
}

func (l *Life) accrueInterest() {
	if l.money.Debt <= 0 {
		l.loan.extended = false // a debt paid off: the next one may be put off once again
	}
	if l.loan.rate > 0 {
		interest := l.money.Debt * l.loan.rate
		l.money.Debt += interest
		l.changeMoney(-interest)
	}
}

func (l *Life) workOffDebt(income float64) float64 {
	if !l.loan.working {
		return l.garnish(income)
	}
	payment := min(l.money.Debt, income*l.c.Life.Debt.WorkShare)
	l.money.Debt -= payment
	l.loan.working = l.money.Debt > 0
	return payment
}

// garnish takes a share of the income to pay a debt that has stood past the credit cap for long enough.
func (l *Life) garnish(income float64) float64 {
	d := l.c.Life.Debt
	if d == nil || d.Distress == nil || l.loan.overYears < d.Distress.GarnishAfter || l.money.Debt <= 0 {
		return 0
	}
	ds := d.Distress
	payment := min(l.money.Debt, income*ds.GarnishShare)
	l.money.Debt -= payment
	return payment
}

// canBankrupt reports whether the debt card offers bankruptcy: the debt has stood past the cap long enough and
// the law of the Territory and year has a way out through the courts.
func (l *Life) canBankrupt() bool {
	d := l.c.Life.Debt
	return d != nil && d.Distress != nil && l.money.Debt > 0 && l.loan.overYears >= d.Distress.BankruptAfter &&
		d.BankruptcyAllowed(l.terr.ID, l.year)
}

// advanceDistress runs after the year's budget. A debt past the credit cap and beyond the Life's cash climbs a
// ladder, one rung a year: cutting back, selling assets, garnishment of the income (taken in workOffDebt) and, from
// the BankruptAfter-th year, a debt card that must be answered, with bankruptcy among the answers where the law
// has it. Paying the debt down below the cap, or off, ends the climb.
func (l *Life) advanceDistress() []Entry {
	d := l.c.Life.Debt
	if d == nil || d.Distress == nil {
		return nil
	}
	limit := l.creditCap() * max(1, l.loan.capFactor)
	if l.money.Debt <= 0 || l.money.Savings >= l.money.Debt || l.money.Debt <= limit {
		l.loan.overYears = 0
		return nil
	}
	ds := d.Distress
	l.loan.overYears++
	var entries []Entry
	switch {
	case l.loan.overYears == 1:
		e := Entry{EventID: "debt_cut_back", Text: ds.CutBack.Text, Kind: KindSystem, Tone: content.ToneHard}
		for _, stat := range sortedKeys(ds.CutBack.Effects) {
			l.apply(stat, ds.CutBack.Effects[stat])
			e.Effects = append(e.Effects, Effect{Stat: stat, Delta: ds.CutBack.Effects[stat]})
		}
		entries = append(entries, e)
	case l.loan.overYears == 2:
		entries = append(entries, l.sellAssets(limit)...)
	case l.loan.overYears == ds.GarnishAfter:
		e := Entry{EventID: "debt_garnishment", Text: ds.GarnishText, Kind: KindSystem, Tone: content.ToneHard}
		for _, stat := range sortedKeys(ds.GarnishEffects) {
			l.apply(stat, ds.GarnishEffects[stat])
			e.Effects = append(e.Effects, Effect{Stat: stat, Delta: ds.GarnishEffects[stat]})
		}
		entries = append(entries, e)
	}
	if l.loan.overYears >= ds.BankruptAfter {
		// The creditors lose patience: any work arrangement ends and the debt card cannot wait for its date.
		l.loan.working, l.loan.due = false, min(l.loan.due, l.year)
	}
	return entries
}

// sellAssets sells the Life's assets, the dearest first, at a loss, until the debt is back under the cap. The
// proceeds go to the creditors.
func (l *Life) sellAssets(limit float64) []Entry {
	ds := l.c.Life.Debt.Distress
	var entries []Entry
	for l.money.Debt > limit && len(l.investment.assets) > 0 {
		best := 0
		for i, a := range l.investment.assets {
			if a.value > l.investment.assets[best].value {
				best = i
			}
		}
		asset := l.investment.assets[best]
		l.investment.assets = slices.Delete(l.investment.assets, best, best+1)
		delete(l.investment.ownedAssets, asset.def.ID)
		l.investment.value -= asset.value
		price := asset.value * ds.SaleDiscount
		l.changeMoney(price - asset.value) // the asset leaves the books at its value and returns as cash at the sale price
		pay := min(l.money.Debt, price)
		l.money.Debt -= pay
		l.changeMoney(0)
		entries = append(entries, Entry{EventID: "debt_asset_sale", Text: strings.ReplaceAll(ds.SaleText, "{asset}", strings.ToLower(asset.def.Title)),
			MoneyChange: price - asset.value, Kind: KindSystem, Tone: content.ToneHard})
	}
	return entries
}

// declareBankruptcy is the court route out of a debt that cannot be paid: the assets and businesses go to the
// creditors, part of the cash with them, the rest of the debt is written off, and no lender will deal with the
// Life for the lockout years.
func (l *Life) declareBankruptcy(event string) Entry {
	d := l.c.Life.Debt
	bk := d.Bankruptcy
	e := Entry{EventID: event, Text: bk.Text, Explanation: d.Why}
	var assets, businesses []string
	for _, a := range l.investment.assets {
		assets = append(assets, a.def.ID)
	}
	for _, b := range l.investment.businesses {
		businesses = append(businesses, b.ID)
	}
	seized := l.loseHoldings(assets, businesses)
	pay := min(l.money.Debt, seized)
	l.money.Debt -= pay
	l.money.NetWorth += pay // the seized holdings settle that part of the debt
	cash := min(max(0, l.money.Savings), bk.PayShare*l.money.Debt)
	l.money.Debt -= cash
	l.money.NetWorth += l.money.Debt // what is left is written off
	l.money.Debt = 0
	l.changeMoney(0)
	l.loan = loan{nextOffer: l.loan.nextOffer, lockedUntil: l.year + bk.LockoutYears}
	l.setFacts(&content.FactHook{Set: []string{content.FactBankrupt}})
	for _, stat := range sortedKeys(bk.Effects) {
		l.apply(stat, bk.Effects[stat])
		e.Effects = append(e.Effects, Effect{Stat: stat, Delta: bk.Effects[stat]})
	}
	return e
}
