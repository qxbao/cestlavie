package engine

import (
	"fmt"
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
	Pending    *Decision
}

type BusinessHolding struct {
	ID, Title  string
	Dark       bool
	Size       int
	Value      float64
	LastProfit float64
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
	Effects                         []ChoiceEffect // hints from the card's own effects; see hints.go
}

type investment struct {
	ownedAssets     map[string]bool
	ownedBusinesses map[string]bool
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
}

type ownedBusiness struct {
	def       content.Business
	stake     float64
	lossYears int
	BusinessHolding
}

const investmentPrefix = "invest:"

func isInvestmentAction(id string) bool { return strings.HasPrefix(id, investmentPrefix) }

func investmentAction(year int, kind, id string) string {
	return investmentPrefix + strconv.Itoa(year) + ":" + kind + ":" + id
}

func (l *Life) Investments() InvestmentView {
	view := InvestmentView{Hobbies: slices.Clone(l.investment.hobbies), Habits: slices.Clone(l.investment.habits),
		Pending: l.investment.decision}
	for _, holding := range l.investment.assets {
		view.Assets = append(view.Assets, AssetHolding{
			ID: holding.def.ID, Title: holding.def.Title, Transport: holding.def.Transport, Value: holding.value,
		})
	}
	for _, holding := range l.investment.businesses {
		view.Businesses = append(view.Businesses, holding.BusinessHolding)
	}
	if l.status != Dead && l.investment.decision == nil {
		view.Options = l.investmentOptions()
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
	add := func(kind, id, title string, price float64, dark bool, risk string, affordable bool, effects content.Effects) {
		options = append(options, SpendOption{
			ID: id, ChoiceID: investmentAction(env.Year, kind, id), Kind: kind, Title: title,
			Price: price, Dark: dark, Risk: risk, Affordable: affordable, Effects: effectsHints(effects),
		})
	}
	for _, def := range c.Assets {
		if def.Available(env) && !l.ownsAsset(def.ID) {
			price := def.PriceAt(l.market.medianIncome)
			add("asset", def.ID, def.Title, price, false, "", l.money.Savings >= price, def.Effects)
		}
	}
	for _, def := range c.Businesses {
		if def.Available(env) && l.businessIndex(def.ID) == -1 {
			price := def.Price * l.market.medianIncome
			add("business", def.ID, def.Title, price, def.Dark, def.Risk, l.money.Savings >= price || l.businessLender() != nil, content.Effects{})
		}
	}
	for _, def := range c.Spends {
		if def.Available(env) && l.canSpend(def) {
			price := def.Price * l.market.medianIncome
			add("spend", def.ID, def.Title, price, def.Dark, def.Risk, l.money.Savings >= price, def.Effects)
		}
	}
	for _, business := range l.investment.businesses {
		add("sell", business.ID, "Bán "+business.Title, 0, business.Dark, "", true, content.Effects{})
	}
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
			l.investment.assets = append(l.investment.assets, ownedAsset{def, price})
			if l.investment.ownedAssets == nil {
				l.investment.ownedAssets = make(map[string]bool)
			}
			l.investment.ownedAssets[id] = true
			l.investment.value += price
			l.changeMoney(0)
			l.refreshInvestmentYear()
			return []Entry{{EventID: action, Title: def.Title, Text: "Việc mua bán đã xong.", MoneyChange: -price}}, nil
		}
	case "business":
		for _, def := range l.c.Investment.Businesses {
			if def.ID == id && def.Available(l.investmentEnv()) && l.businessIndex(id) == -1 {
				return l.openBusiness(def)
			}
		}
	case "sell":
		if i := l.businessIndex(id); i >= 0 {
			holding := l.investment.businesses[i]
			l.removeBusiness(i)
			l.changeMoney(holding.Value)
			l.refreshInvestmentYear()
			return []Entry{{EventID: action, Title: holding.Title, Text: "Bạn đã bán cơ nghiệp.", MoneyChange: holding.Value}}, nil
		}
	case "spend":
		for _, def := range l.c.Investment.Spends {
			if def.ID == id && def.Available(l.investmentEnv()) && l.canSpend(def) && def.Price*l.market.medianIncome <= l.money.Savings {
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
	if debt == nil || l.money.Debt != 0 || l.pendingDebt != "" {
		return nil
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
		l.investment.decision, l.investment.target = nil, ""
		return nil, nil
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
			l.loan = loan{due: l.money.Year + l.c.Life.Debt.Term, rate: lender.Rate, nextOffer: l.loan.nextOffer}
		} else if l.money.Savings < price {
			return nil, fmt.Errorf("savings no longer cover %q", target)
		}
		l.investment.businesses = append(l.investment.businesses, ownedBusiness{def: def, stake: price,
			BusinessHolding: BusinessHolding{ID: def.ID, Title: def.Title, Dark: def.Dark, Size: 1, Value: price}})
		if l.investment.ownedBusinesses == nil {
			l.investment.ownedBusinesses = make(map[string]bool)
		}
		l.investment.ownedBusinesses[def.ID] = true
		l.investment.value += price
		l.changeMoney(0)
		l.investment.decision, l.investment.target = nil, ""
		l.refreshInvestmentYear()
		return []Entry{{EventID: card.EventID, Title: card.Title, Text: "Bạn đã mở cơ nghiệp."}}, nil
	}
	return nil, fmt.Errorf("unknown Business %q", target)
}

func (l *Life) canSpend(def content.Spend) bool {
	if def.MoveTo != "" && def.MoveTo == l.terr.ID {
		return false
	}
	if def.MaxPerYear > 0 && l.investment.spentYear == l.money.Year && l.investment.spent[def.ID] >= def.MaxPerYear {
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
	if l.investment.spentYear != l.money.Year || l.investment.spent == nil {
		l.investment.spentYear, l.investment.spent = l.money.Year, make(map[string]int)
	}
	l.investment.spent[def.ID]++
	entry := Entry{EventID: action, Title: def.Title, Text: def.Text, MoneyChange: (def.Effects.Money - def.Price) * l.market.medianIncome}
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
	l.moveTo(def.MoveTo, l.money.Year, &entry)
	l.moveWithin(def.Residence, &entry)
	l.schedule(def.Plan, l.money.Year)
	l.refreshInvestmentYear()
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
	if len(inv.assets)+len(inv.businesses)+len(inv.habits)+len(inv.hobbies) == 0 {
		return nil
	}
	median := l.market.medianIncome
	for _, asset := range inv.assets {
		// RealUpkeep is in real money already; relative upkeep scales with the median income.
		l.money.YearlyIncome += (asset.def.Yield-asset.def.Upkeep+asset.def.Effects.Money)*median - asset.def.RealUpkeep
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
	var entries []Entry
	if len(inv.businesses) != 0 {
		random := l.workRand(l.year, 0xe5baa29d)
		for i := 0; i < len(inv.businesses); {
			business := &inv.businesses[i]
			if business.Dark {
				l.apply(content.StatHeat, 1)
				if random.Float64() < float64(l.stats.Heat)/5000 {
					entries = append(entries, Entry{EventID: "business_raid", Title: business.Title, Text: "Cơ nghiệp của bạn bị khám xét và tịch thu.", MoneyChange: -business.Value})
					l.removeBusiness(i)
					continue
				}
			}
			skills := float64(l.skills["commerce"]) / 300
			profit := business.def.Return * (0.3 + skills - l.economy.unrest + random.Float64() - 0.5)
			business.LastProfit = profit * float64(business.Size) * median
			l.money.YearlyIncome += business.LastProfit
			switch {
			case profit < 0:
				business.lossYears++
				if business.Size == 1 && business.lossYears >= 2 {
					entries = append(entries, Entry{EventID: "business_bankruptcy", Title: business.Title, Text: "Cơ nghiệp thua lỗ quá lâu và phải đóng cửa.", MoneyChange: -business.Value})
					l.removeBusiness(i)
					continue
				}
				business.Size = max(1, business.Size-1)
			case profit > business.def.Return*0.65:
				business.lossYears = 0
				business.Size = min(5, business.Size+1)
			default:
				business.lossYears = 0
			}
			value := business.stake * float64(business.Size)
			delta := value - business.Value
			if delta != 0 {
				business.Value = value
				inv.value += delta
				l.changeMoney(delta)
			}
			i++
		}
	}
	if l.Age() >= adultAge {
		l.updateIncomeRank()
	}
	return entries
}
