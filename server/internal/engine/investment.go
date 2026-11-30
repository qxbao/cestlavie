package engine

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"cestlavie/server/content"
)

// AssetHolding describes an Asset owned by a Life.
type AssetHolding struct {
	ID, Title, Transport string
	Value                float64
}

// InvestmentView is the player's holdings and spending options as of the displayed year.
type InvestmentView struct {
	Assets     []AssetHolding
	Businesses []BusinessHolding
	Hobbies    []HobbyHolding
	Habits     []HabitHolding
	Options    []SpendOption
	Lifestyle  []LifestyleView // the settings of "Lối sống" with the chosen option marked
	Autos      []AutoView      // the recurring spends the player can switch on
	MaxStakes  int             // businesses a Life can hold at once
	Pending    *Decision
	// HomeItems are what the Life's home has now, in a fixed order: electricity, a bank account and the appliances
	// and links of the material world (shown under "Những thứ bạn có").
	HomeItems []string
}

// BusinessHolding is a business the Life holds. Actions (view only) are what can be done with it now.
type BusinessHolding struct {
	ID, Title  string
	Dark       bool
	Scale      float64 // 1 is a one-person shop; it grows and shrinks by factors (ADR 0021)
	Staff      int     // derived from Scale
	Years      int
	Value      float64
	LastProfit float64
	Pledged    float64 // a loan pledged on the business
	Stage      string  // the name of its Scale band: a small shop, a company, a group
	Tone       string  // "good" or "hard" after a year of either, else ""
	Trouble    bool    // a failed closure roll last year: a second one in a row closes the business
	// OwnerShare is the part the Life owns (1 until a Funding round); Value is that part of the Valuation, the whole
	// business's worth (ADR 0021). Fund is the investors' money still in the business.
	OwnerShare float64
	Valuation  float64
	Fund       float64
	Venture    bool // a Venture: it can leap in Scale and take Funding rounds
	Managed    bool // a hired manager runs it
	// ClosureRisk is the chance that next year's roll fails (a shop closes or warns, a large business shrinks or, in
	// trouble, goes bankrupt); Profits are the owner's profits of the last years, oldest first.
	ClosureRisk float64
	Profits     []float64
	Actions     []BusinessAction
}

// LifestyleView is one setting of "Lối sống"; ChoiceID of each option selects it.
type LifestyleView struct {
	ID, Title, Text string
	Options         []LifestyleOptionView
}

type LifestyleOptionView struct {
	ID, ChoiceID, Title, Text string
	Selected                  bool
	Effects                   []ChoiceEffect // the stat changes it brings (exact), with Cost and Return below
	Cost, Return, Spread      float64        // years of median income per year (cost), a real yearly return and its swing
	Every                     int
}

// AutoView is a recurring spend: while On, it is taken every Every years once savings are several times its price.
type AutoView struct {
	ID, ChoiceID, Title, Variant string
	Price                        float64
	Every                        int
	On                           bool
}

type HobbyHolding struct {
	ID, Title string
	Level     int
}

type HabitHolding struct {
	ID, Title string
	Addicted  bool
}

// SpendOption is a quote a player can use through Choose at the displayed year.
type SpendOption struct {
	ID, ChoiceID, Kind, Title, Risk string
	Price                           float64
	Dark, Affordable                bool
	Effects                         []ChoiceEffect // the exact stat changes of the card's own effects; see hints.go
	// Group folds options into one row with a pill per Variant; GroupTitle and GroupText are shown on the row.
	Group, GroupTitle, GroupText, Variant string
	Hint                                  string // the line under a plan row
	Plan                                  bool   // the row schedules a card for next year
	// JobSearch marks the row that starts the job search; Taken shows it as already done this year (it is then
	// not available: the search runs once a year, from this row or the "Tìm việc" button).
	JobSearch, Taken bool
	// Shortfall is what the Life's savings lack for the price of an unaffordable row (0 otherwise); Confirm asks
	// the player for a second press (content `confirm`).
	Shortfall float64
	Confirm   bool
	Locked    string // why a row that cannot be used now is shown locked (the plan row at the business cap)
}

type investment struct {
	lifestyle       map[string]string // group id -> chosen option id
	idleNudged      int               // the year the idle-savings line was last given
	auto            map[string]bool   // spend id -> switched on
	autoLast        map[string]int    // spend id -> the year it last fired
	tradeYears      map[string]int    // Occupation id -> years held
	offerLoan       bool              // the business being offered is paid with a loan
	ownedAssets     map[string]bool
	ownedBusinesses map[string]bool
	pastBusinesses  map[string]int // business type id -> years the Life owned one that is gone (closed, sold, seized)
	assets          []ownedAsset
	businesses      []ownedBusiness
	hobbies         []HobbyHolding
	habits          []HabitHolding
	spent           map[string]int
	spentYear       int
	value           float64
	decision        *Decision
	target          string
}

type ownedAsset struct {
	def   content.Asset
	value float64
	terr  *content.Territory // where it stands: land and buildings keep that place's prices after an emigration
}

// assetMedian is the median income of the place an asset stands in this year (the Life's own when it lives there).
func (l *Life) assetMedian(a *ownedAsset) float64 {
	if a.terr == nil || a.terr == l.terr {
		return l.market.medianIncome
	}
	return economyAt(a.terr, l.year, l.worldLine).market().medianIncome
}

type ownedBusiness struct {
	def        content.Business
	book       float64 // the money put into it and not taken out: the floor of its valuation
	avgProfit  float64 // the smoothed yearly profit (real money) its valuation reads
	lossYears  int
	scaledYear int     // the year of its last Mở rộng or Thu hẹp (0: never)
	expandCost float64 // what the last Mở rộng cost, given back in part by a closure the year after
	braced     bool    // shrunk since the last closure roll: that roll is milder
	roundMark  float64 // the post-money value of its last Funding round, losing venture.round_decay a year
	famed      bool    // its founder has had the Renown of business_rules.founder
	// terr is where a business left behind under a manager stands after its owner moved away (nil: the Life's own
	// Territory): it keeps that market's incomes and prices.
	terr *content.Territory
	BusinessHolding
}

const investmentPrefix = "invest:"

func isInvestmentAction(id string) bool { return strings.HasPrefix(id, investmentPrefix) }

// BusinessActionID is the choice id that opens a business directly at the displayed year, financed by the card
// that follows. Players reach a business through the plan row; simulations and tools use this shortcut.
func BusinessActionID(year int, id string) string { return investmentAction(year, "business", id) }

func investmentAction(year int, kind, id string) string {
	return investmentPrefix + strconv.Itoa(year) + ":" + kind + ":" + id
}

func (l *Life) Investments() InvestmentView {
	view := InvestmentView{Hobbies: slices.Clone(l.investment.hobbies), Habits: slices.Clone(l.investment.habits),
		Pending: l.investment.decision, MaxStakes: l.c.Investment.BusinessRules.MaxStakes, HomeItems: l.HomeItems()}
	for _, holding := range l.investment.assets {
		view.Assets = append(view.Assets, AssetHolding{
			ID: holding.def.ID, Title: holding.def.Title, Transport: holding.def.Transport, Value: holding.value,
		})
	}
	editable := l.status != Dead && l.investment.decision == nil
	for _, holding := range l.investment.businesses {
		h := holding.BusinessHolding
		h.Profits = slices.Clone(h.Profits)
		next := holding
		next.Years++
		h.ClosureRisk = l.closureRisk(&next)
		if editable {
			h.Actions = l.businessActions(holding)
		}
		view.Businesses = append(view.Businesses, h)
	}
	if editable {
		view.Options = l.investmentOptions()
		view.Lifestyle = l.lifestyleViews()
		view.Autos = l.autoViews()
	}
	return view
}

func (l *Life) investmentOptions() []SpendOption {
	c := l.c.Investment
	if !l.hasInvestmentCatalogue() {
		return nil
	}
	env := l.investmentEnv()
	var options []SpendOption
	add := func(kind, id, title string, price float64, dark bool, risk string, affordable bool, effects content.Effects) *SpendOption {
		o := SpendOption{
			ID: id, ChoiceID: investmentAction(env.Year, kind, id), Kind: kind, Title: title,
			Price: price, Dark: dark, Risk: risk, Affordable: affordable, Effects: exactEffects(effects),
		}
		if !affordable && price > l.money.Savings {
			o.Shortfall = price - max(0, l.money.Savings)
		}
		options = append(options, o)
		return &options[len(options)-1]
	}
	lender := l.businessLender()
	for _, def := range c.Assets {
		if def.Available(env) && !l.ownsAsset(def.ID) {
			price := def.PriceAt(l.market.medianIncome)
			o := add("asset", def.ID, def.Title, price, false, "", l.money.Savings >= price, def.Effects)
			o.Hint = assetHint(def)
			// Said before the purchase, not learned the next year (playtest 2026-12-01: a house and a car bought outright
			// left a retired official below subsistence the year after).
			if o.Affordable && l.money.Savings-price < essentialYear*l.market.medianIncome {
				o.Hint += " " + leanAfterBuying
			}
			if def.Credit && lender != nil {
				// "Buy outright" and "on credit" are variants of one row.
				o.Group, o.GroupTitle, o.GroupText, o.Variant = "asset_"+def.ID, def.Title, "Mua đứt hoặc trả dần theo khoản vay.", "mua đứt"
				c := add("assetcredit", def.ID, def.Title+" (trả góp)", price, false, "", true, def.Effects)
				c.Group, c.GroupTitle, c.GroupText, c.Variant = o.Group, o.GroupTitle, o.GroupText, "trả góp"
			}
		}
	}
	// Each asset held can be sold back at the content's rate (the row asks twice, like a business sale).
	for _, holding := range l.investment.assets {
		title := strings.ReplaceAll(c.AssetSale.Title, "{asset}", strings.ToLower(holding.def.Title))
		add("sellasset", holding.def.ID, title, holding.value*c.AssetSale.Rate, false, "", true, content.Effects{})
	}
	for _, def := range c.Spends {
		taken := def.JobSearch && l.searchedIn(env.Year)
		// The plan row of a new business stays, locked with its reason, while the Life holds all it can.
		full := def.Plan != nil && def.Plan.Event == content.BusinessOfferID && len(l.investment.businesses) >= c.BusinessRules.MaxStakes
		why := ""
		if def.Available(env) {
			why = def.LockedBy(env)
		}
		// A row a spend of this year rules out stays listed, locked with the reason (2026-12-01 playtest: lying low
		// vanished, or failed with a bare "unavailable", once the gang had taken protection money that year).
		if why == "" && def.Available(env) && l.investment.spentYear == l.money.Year && l.excludedNow(def) {
			why = excludedLine
		}
		if def.Available(env) && (taken || full || why != "" || l.canSpend(def)) {
			price := def.Price * l.market.medianIncome
			cash := l.spendCash(def)
			o := add("spend", def.ID, def.Title, price, def.Dark, def.Risk, cash >= price && !taken && !full && why == "", def.Effects)
			if why != "" {
				o.Locked = why
			} else if full {
				o.Locked = c.BusinessRules.Locked.StakesFull
			} else if !o.Affordable && !taken {
				o.Shortfall = max(0, price-max(0, cash)) // short of the household's money for a spend asked of the parents
			}
			o.Hint, o.Plan, o.JobSearch, o.Taken, o.Confirm = def.Hint, def.Plan != nil, def.JobSearch, taken, def.Confirm
			if def.Group != "" {
				for _, g := range c.SpendGroups {
					if g.ID == def.Group {
						o.Group, o.GroupTitle, o.GroupText, o.Variant = g.ID, g.Title, g.Text, def.Variant
					}
				}
			}
		}
	}
	options = append(options, l.officeOptions(env)...)
	for _, habit := range c.Habits {
		if l.habitIndex(habit.ID) >= 0 {
			add("quit", habit.ID, habit.Quit.Title, 0, false, "", true, content.Effects{})
		}
	}
	return options
}

func (l *Life) hasInvestmentCatalogue() bool {
	c := &l.c.Investment
	return len(c.Assets)+len(c.Businesses)+len(c.Spends) != 0
}

func (l *Life) chooseInvestment(action string) ([]Entry, error) {
	at, rest, ok := strings.Cut(strings.TrimPrefix(action, investmentPrefix), ":")
	year, err := strconv.Atoi(at)
	kind, id, found := strings.Cut(rest, ":")
	if !ok || err != nil || !found || id == "" {
		return nil, fmt.Errorf("invalid investment action %q", action)
	}
	if l.investment.decision != nil && year != l.money.Year {
		return nil, fmt.Errorf("the investment card belongs to year %d", l.money.Year)
	}
	if err := l.advanceToWorkYear(year); err != nil {
		return nil, err
	}
	if l.investment.decision != nil {
		return l.answerInvestment(action, kind, id)
	}
	switch kind {
	case "asset":
		for _, def := range l.c.Investment.Assets {
			if def.ID != id || !def.Available(l.investmentEnv()) || l.ownsAsset(id) {
				continue
			}
			price := def.PriceAt(l.market.medianIncome)
			if price > l.money.Savings {
				break
			}
			l.investment.assets = append(l.investment.assets, ownedAsset{def, price, l.terr})
			if l.investment.ownedAssets == nil {
				l.investment.ownedAssets = make(map[string]bool)
			}
			l.investment.ownedAssets[id] = true
			l.investment.value += price
			l.changeMoney(0)
			l.refreshInvestmentYear()
			return []Entry{{EventID: action, Title: def.Title, Text: "Bạn mua " + strings.ToLower(def.Title) + ".", MoneyChange: -price}}, nil
		}
	case "business":
		for _, def := range l.c.Investment.Businesses {
			if def.ID == id && def.Available(l.investmentEnv()) && l.businessIndex(id) == -1 {
				return l.openBusiness(def)
			}
		}
	case "biz":
		return l.chooseBusiness(action, id)
	case "sell":
		if l.businessIndex(id) >= 0 {
			return l.chooseBusiness(action, "sell."+id)
		}
	case "sellasset":
		if i := slices.IndexFunc(l.investment.assets, func(a ownedAsset) bool { return a.def.ID == id }); i >= 0 {
			return []Entry{l.sellAsset(action, i)}, nil
		}
	case "assetcredit":
		for _, def := range l.c.Investment.Assets {
			lender := l.businessLender()
			if def.ID != id || !def.Credit || lender == nil || !def.Available(l.investmentEnv()) || l.ownsAsset(id) {
				continue
			}
			price := def.PriceAt(l.market.medianIncome)
			l.money.Debt = price
			l.loan = l.newLoan(lender, l.money.Year+l.c.Life.Debt.Term)
			l.investment.assets = append(l.investment.assets, ownedAsset{def, price, l.terr})
			if l.investment.ownedAssets == nil {
				l.investment.ownedAssets = make(map[string]bool)
			}
			l.investment.ownedAssets[id] = true
			l.investment.value += price
			l.changeMoney(0)
			l.refreshInvestmentYear()
			return []Entry{{EventID: action, Title: def.Title, Text: "Bạn mua trả góp, khoản vay sẽ trả dần.", MoneyChange: 0}}, nil
		}
	case "office":
		return l.bidOffice(action, id)
	case "set":
		return l.setLifestyle(action, id)
	case "auto":
		return l.toggleAuto(action, id)
	case "spend":
		for _, def := range l.c.Investment.Spends {
			if env := l.investmentEnv(); def.ID == id && def.Available(env) && def.LockedBy(env) == "" && l.canSpend(def) && def.Price*l.market.medianIncome <= l.spendCash(def) {
				return []Entry{l.takeSpend(action, def)}, nil
			}
		}
	case "quit":
		if l.habitIndex(id) >= 0 {
			for _, def := range l.c.Investment.Habits {
				if def.ID == id {
					l.askInvestment(id, def.Quit.ID, def.Quit.Title, def.Quit.Text, "quitting", def.Quit.Scene,
						ChoiceOption{ID: "yes", Label: "Thử bỏ từ hôm nay", Risk: RiskMedium})
					return nil, nil
				}
			}
		}
	}
	return nil, fmt.Errorf("investment action %q is unavailable", action)
}

func (l *Life) ownsAsset(id string) bool {
	return l.investment.ownedAssets[id]
}

func (l *Life) investmentEnv() content.Env {
	return l.envAt(l.money.Year)
}

func (l *Life) businessIndex(id string) int {
	return slices.IndexFunc(l.investment.businesses, func(b ownedBusiness) bool { return b.ID == id })
}

func (l *Life) habitIndex(id string) int {
	return slices.IndexFunc(l.investment.habits, func(h HabitHolding) bool { return h.ID == id })
}

func (l *Life) hobbyIndex(id string) int {
	return slices.IndexFunc(l.investment.hobbies, func(h HobbyHolding) bool { return h.ID == id })
}

func (l *Life) businessLender() *content.Lender {
	debt := l.c.Life.Debt
	if debt == nil || l.money.Debt != 0 || l.pendingDebt != "" || l.locked(l.money.Year) {
		return nil
	}
	// A pledge goes to the cheapest secured lender of the year (a bank from 1880): a mortgage on an office tower is
	// not a loan from the family (2026-11-30 playtest).
	var pick *content.Lender
	for i := range debt.Lenders {
		if lender := &debt.Lenders[i]; lender.Secured && lenderInYear(*lender, l.money.Year) && (pick == nil || lender.Rate < pick.Rate) {
			pick = lender
		}
	}
	if pick != nil {
		return pick
	}
	for i := range debt.Lenders {
		if lenderInYear(debt.Lenders[i], l.money.Year) {
			return &debt.Lenders[i]
		}
	}
	return nil
}

func (l *Life) openBusiness(def content.Business) ([]Entry, error) {
	var choices []ChoiceOption
	if l.money.Savings >= def.Price*l.market.medianIncome {
		choices = append(choices, ChoiceOption{ID: "capital", Label: "Dùng tiền dành dụm", Risk: def.Risk})
	}
	if lender := l.businessLender(); lender != nil {
		choices = append(choices, ChoiceOption{ID: "loan", Label: interestLabel("Vay tiền từ "+lender.Name, lender.Rate),
			Risk: riskier(def.Risk, loanRisk(lender.Rate))})
	}
	if len(choices) == 0 {
		return nil, fmt.Errorf("no financing is available for %q", def.ID)
	}
	l.askInvestment(def.ID, "business_open_"+def.ID, def.Title, def.Text, "finance", def.Scene, choices...)
	return nil, nil
}

func (l *Life) askInvestment(target, event, title, message, kind string, scene []string, choices ...ChoiceOption) {
	choices = append(choices, ChoiceOption{ID: "cancel", Label: "Để khi khác", Risk: RiskLow})
	for i := range choices {
		choices[i].ID = investmentAction(l.money.Year, kind, choices[i].ID)
	}
	l.investment.decision = &Decision{EventID: event, Title: title, Text: message, Choices: choices, Picture: l.picture(scene)}
	l.investment.target = target
}

func (l *Life) answerInvestment(action, kind, answer string) ([]Entry, error) {
	card := l.investment.decision
	if !slices.ContainsFunc(card.Choices, func(option ChoiceOption) bool { return option.ID == action }) {
		return nil, fmt.Errorf("choice %q does not belong to card %q", action, card.EventID)
	}
	target := l.investment.target
	if answer == "cancel" {
		l.investment.decision, l.investment.target, l.investment.offerLoan = nil, "", false
		return nil, nil
	}
	if kind == "bizpay" || kind == "bizstaff" {
		return l.answerBizOffer(card, kind, answer)
	}
	if kind == "quitting" {
		i := l.habitIndex(target)
		message := "Bạn đã bỏ được thói quen này."
		if l.investment.habits[i].Addicted && l.workRand(l.money.Year, 0xb08ba4cd).Float64() < .5 {
			message = "Cơn thèm lại trở về. Lần này bạn chưa bỏ được."
		} else {
			l.investment.habits = slices.Delete(l.investment.habits, i, i+1)
		}
		l.investment.decision, l.investment.target = nil, ""
		l.refreshInvestmentYear()
		return []Entry{{EventID: card.EventID, Title: card.Title, Text: message}}, nil
	}
	for _, def := range l.c.Investment.Businesses {
		if def.ID != target {
			continue
		}
		price := def.Price * l.market.medianIncome
		if answer == "loan" {
			lender := l.businessLender()
			if lender == nil {
				return nil, fmt.Errorf("the loan for %q is unavailable", target)
			}
			l.money.Debt = price
			l.loan = l.newLoan(lender, l.money.Year+l.c.Life.Debt.Term)
		} else if l.money.Savings < price {
			return nil, fmt.Errorf("savings no longer cover %q", target)
		}
		l.addBusiness(l.openedBusiness(&def, 0))
		l.investment.decision, l.investment.target = nil, ""
		l.refreshInvestmentYear()
		return []Entry{{EventID: card.EventID, Title: card.Title, Text: "Bạn đã mở cơ nghiệp."}}, nil
	}
	return nil, fmt.Errorf("unknown Business %q", target)
}

// excludedLine is the lock of a row ruled out by a spend of the same year.
const excludedLine = "Năm nay bạn đã chọn một việc không đi cùng được với việc này."

// excludedNow reports whether a spend taken this year excludes def, or def excludes one taken this year.
func (l *Life) excludedNow(def content.Spend) bool {
	for _, id := range def.Excludes {
		if l.investment.spent[id] > 0 {
			return true
		}
	}
	for _, other := range l.c.Investment.Spends {
		if l.investment.spent[other.ID] > 0 && slices.Contains(other.Excludes, def.ID) {
			return true
		}
	}
	return false
}

func (l *Life) canSpend(def content.Spend) bool {
	if !def.OpenIn(l.confinement()) {
		return false
	}
	if def.JobSearch && !l.canSearchWork(l.money.Year) {
		return false
	}
	if def.Plan != nil && (slices.ContainsFunc(l.plans, func(p plan) bool { return p.event == def.Plan.Event }) ||
		def.Plan.Event == content.BusinessOfferID && len(l.investment.businesses) >= l.c.Investment.BusinessRules.MaxStakes) {
		return false
	}
	if def.MoveTo != "" && def.MoveTo == l.terr.ID {
		return false
	}
	if def.MaxPerYear > 0 && l.investment.spentYear == l.money.Year && l.investment.spent[def.ID] >= def.MaxPerYear {
		return false
	}
	if l.investment.spentYear == l.money.Year && l.excludedNow(def) {
		return false
	}
	if def.Hobby != "" {
		i := l.hobbyIndex(def.Hobby)
		if i < 0 {
			return len(l.investment.hobbies) < 3
		}
		for _, hobby := range l.c.Investment.Hobbies {
			if hobby.ID == def.Hobby {
				return l.investment.hobbies[i].Level < hobby.MaxLevel
			}
		}
	}
	return true
}

func (l *Life) takeSpend(action string, def content.Spend) Entry {
	entry := l.applySpend(action, def)
	l.refreshInvestmentYear()
	return entry
}

// applySpend takes a spend: its price, effects, Deed, Hobby, Habit, move and plan. It leaves the year snapshot alone.
func (l *Life) applySpend(action string, def content.Spend) Entry {
	if l.investment.spentYear != l.money.Year || l.investment.spent == nil {
		l.investment.spentYear, l.investment.spent = l.money.Year, make(map[string]int)
	}
	l.investment.spent[def.ID]++
	entry := Entry{EventID: action, Title: def.Title, Text: def.Text, MoneyChange: (def.Effects.Money - def.Price) * l.market.medianIncome}
	if def.Household && l.atHome() {
		// The parents pay: the price leaves the household, not the Life's own money.
		l.payFromHousehold(def.Price * l.market.medianIncome)
		entry.MoneyChange = def.Effects.Money * l.market.medianIncome
	}
	l.changeMoney(entry.MoneyChange)
	for _, stat := range sortedKeys(def.Effects.Stats) {
		delta := def.Effects.Stats[stat]
		l.apply(stat, delta)
		entry.Effects = append(entry.Effects, Effect{Stat: stat, Delta: delta})
	}
	if def.Deed != "" {
		l.deeds = append(l.deeds, Deed{Year: l.money.Year, Age: l.money.Year - l.birthYear, Kind: def.Deed, EventID: action})
	}
	if def.Hobby != "" {
		l.practiceHobby(def.Hobby)
	}
	if def.Habit != "" {
		l.takeHabit(def.Habit)
	}
	l.setFacts(def.Facts)
	l.moveTo(def.MoveTo, l.money.Year, &entry)
	l.moveWithin(def.Residence, &entry)
	l.visitHome(def.VisitHome, l.money.Year)
	l.schedule(def.Plan, l.money.Year, "")
	if def.JobSearch {
		l.jobSearchYear, l.jobSearchFrom = l.money.Year, l.jobID()
	}
	return entry
}

func (l *Life) practiceHobby(id string) {
	if i := l.hobbyIndex(id); i >= 0 {
		l.investment.hobbies[i].Level++
		return
	}
	for _, def := range l.c.Investment.Hobbies {
		if def.ID == id {
			l.investment.hobbies = append(l.investment.hobbies, HobbyHolding{ID: id, Title: def.Title, Level: 1})
			return
		}
	}
}

func (l *Life) takeHabit(id string) {
	if l.habitIndex(id) >= 0 {
		return
	}
	for _, def := range l.c.Investment.Habits {
		if def.ID == id {
			l.investment.habits = append(l.investment.habits, HabitHolding{ID: id, Title: def.Title})
			return
		}
	}
}

func (l *Life) removeBusiness(i int) {
	value := l.investment.businesses[i].Value
	if l.investment.pastBusinesses == nil {
		l.investment.pastBusinesses = map[string]int{}
	}
	l.investment.pastBusinesses[l.investment.businesses[i].ID] += max(1, l.investment.businesses[i].Years)
	delete(l.investment.ownedBusinesses, l.investment.businesses[i].ID)
	l.investment.value -= value
	l.investment.businesses = slices.Delete(l.investment.businesses, i, i+1)
	l.changeMoney(-value)
}

func (l *Life) loseHoldings(assets, businesses []string) float64 {
	var loss float64
	for _, id := range assets {
		for i, asset := range l.investment.assets {
			if asset.def.ID == id {
				delete(l.investment.ownedAssets, id)
				l.investment.assets = slices.Delete(l.investment.assets, i, i+1)
				l.investment.value -= asset.value
				l.changeMoney(-asset.value)
				loss += asset.value
				break
			}
		}
	}
	for _, id := range businesses {
		if i := l.businessIndex(id); i >= 0 {
			loss += l.investment.businesses[i].Value
			l.removeBusiness(i)
		}
	}
	return loss
}

// An optional spend can change the snapshot of the last lived year.
func (l *Life) refreshInvestmentYear() {
	l.lifeHappiness[len(l.lifeHappiness)-1] = int32(l.stats.Happiness)
	if l.cur != nil {
		l.cur.Money, l.cur.Stats = l.money, l.stats
		l.cur.Residence = l.Residence()
		l.cur.Work = l.Work()
		if l.pendingDebt == content.DebtDueID {
			card := l.debtCard()
			card.Picture = l.cur.Decision.Picture
			l.cur.Decision = card
		} else if l.pending != nil {
			l.cur.Decision = l.Pending()
		}
	}
}

func (l *Life) advanceInvestments() []Entry {
	inv := &l.investment
	if job := l.work.job; job != nil && !l.work.retired {
		if inv.tradeYears == nil {
			inv.tradeYears = make(map[string]int)
		}
		inv.tradeYears[job.ID]++ // the years in a trade count towards the business types that draw on it
	}
	median := l.market.medianIncome
	entries := l.advanceAutos()
	entries = append(entries, l.advanceLifestyle()...)
	l.applyFactUpkeep()
	for i := range inv.assets {
		if a := &inv.assets[i]; a.def.Appreciates && a.def.RealPrice == 0 && median > 0 {
			if delta := a.def.Price*l.assetMedian(a) - a.value; delta != 0 { // the asset's worth follows incomes; the cash stays
				a.value += delta
				inv.value += delta
				l.changeMoney(delta)
			}
		}
	}
	if e, ok := l.idleSavingsNudge(); ok {
		entries = append(entries, e)
	}
	for i := range inv.assets {
		// RealUpkeep is in real money already; relative upkeep and rent scale with the median income of the place.
		asset := &inv.assets[i]
		l.money.YearlyIncome += (asset.def.Yield-asset.def.Upkeep+asset.def.Effects.Money)*l.assetMedian(asset) - asset.def.RealUpkeep
		for stat, delta := range asset.def.Effects.Stats {
			l.apply(stat, delta)
		}
	}
	if f := l.activeFocus(l.year); f != nil && f.Hobbies {
		for _, hobby := range inv.hobbies {
			l.apply(content.StatHappiness, min(2, hobby.Level))
		}
	}
	if len(inv.habits) != 0 {
		random := l.workRand(l.year, 0xcea67897)
		for i := range inv.habits {
			habit := &inv.habits[i]
			for _, def := range l.c.Investment.Habits {
				if def.ID != habit.ID {
					continue
				}
				habit.Addicted = habit.Addicted || random.Float64() < def.AddictionRisk
				cost := 1.0
				if habit.Addicted {
					cost = 1.5
				}
				l.money.YearlyIncome -= def.Cost * cost * median
				l.apply(content.StatHealth, -def.HealthCost)
				break
			}
		}
	}
	entries = append(entries, l.advanceBusinesses()...)
	if l.Age() >= adultAge {
		l.updateIncomeRank()
	}
	return entries
}

// sellAsset sells the held asset at index i at the content's rate: it leaves the books at its value and comes back as
// cash at the sale price, so the Money change is the loss on the sale.
func (l *Life) sellAsset(action string, i int) Entry {
	asset := l.investment.assets[i]
	sale := l.c.Investment.AssetSale
	l.investment.assets = slices.Delete(l.investment.assets, i, i+1)
	delete(l.investment.ownedAssets, asset.def.ID)
	l.investment.value -= asset.value
	price := asset.value * sale.Rate
	l.changeMoney(price - asset.value)
	l.refreshInvestmentYear()
	name := strings.ToLower(asset.def.Title)
	return Entry{EventID: action, Title: strings.ReplaceAll(sale.Title, "{asset}", name),
		Text: strings.ReplaceAll(sale.Text, "{asset}", name), MoneyChange: price - asset.value}
}

// essentialYear is a year of essential spending in median incomes (the subsistence floor of money.go), and
// leanAfterBuying the warning on a purchase that leaves less than that in cash.
const (
	essentialYear   = 0.55
	leanAfterBuying = "Mua đứt xong, tiền mặt còn lại không đủ cho một năm chi tiêu thiết yếu."
)

// assetHint is the line under an asset row: what it brings or costs a year against its price, and what it is for.
func assetHint(def content.Asset) string {
	price, net := def.Price, def.Yield-def.Upkeep
	if def.RealPrice > 0 {
		price, net = def.RealPrice, -def.RealUpkeep
	}
	var parts []string
	if pct := int(math.Round(math.Abs(net) / price * 100)); price > 0 {
		switch {
		case net > 0 && pct > 0:
			parts = append(parts, fmt.Sprintf("Mỗi năm thu về khoảng %d%% giá mua, đã trừ chi phí giữ.", pct))
		case net < 0 && pct > 0:
			parts = append(parts, fmt.Sprintf("Không sinh lời, mỗi năm tốn khoảng %d%% giá mua để giữ.", pct))
		case def.Yield == 0:
			parts = append(parts, "Không sinh lời.")
		}
	}
	if def.Transport != "" {
		parts = append(parts, "Dùng để đi lại.")
	}
	if def.Hint != "" {
		parts = append(parts, def.Hint)
	}
	return strings.Join(parts, " ")
}
