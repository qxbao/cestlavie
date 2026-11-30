package engine

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"cestlavie/server/content"
)

// "Lối sống" (1in8b's Ways of living): settings that apply every year (where savings are kept, gift-giving,
// insurance, diet) and recurring spends the player switches on. Both are choices in the log
// (invest:<year>:set:<group>.<option>, invest:<year>:auto:<spend>), so a Life replays exactly.

const (
	lifestyleStream = 0x31f3b2a9c07d44e1 // the yearly draw of the savings return, apart from every other stream
	// savingsGroup is the lifestyle group whose options carry a return on the savings.
	savingsGroup = "savings"
	// autoSafety: a recurring spend fires only while savings are at least this many times its price.
	autoSafety = 5.0
)

// lifestyleOption is the option of a group the Life holds now: the chosen one while it is available, else the default.
func (l *Life) lifestyleOption(g *content.LifestyleGroup, env content.Env) *content.LifestyleOption {
	if o := g.Option(l.investment.lifestyle[g.ID]); o != nil && o.Available(env) {
		return o
	}
	if o := g.Option(g.Default); o != nil && o.Available(env) {
		return o
	}
	// The default does not exist here and now (no bank in the village): the first option that does.
	for i := range g.Options {
		if g.Options[i].Available(env) {
			return &g.Options[i]
		}
	}
	return g.Option(g.Default)
}

func (l *Life) lifestyleViews() []LifestyleView {
	groups := l.c.Investment.Lifestyle
	if len(groups) == 0 {
		return nil
	}
	env := l.investmentEnv()
	out := make([]LifestyleView, 0, len(groups))
	for gi := range groups {
		g := &groups[gi]
		held := l.lifestyleOption(g, env)
		view := LifestyleView{ID: g.ID, Title: g.Title, Text: g.Text}
		for oi := range g.Options {
			o := &g.Options[oi]
			if !o.Available(env) {
				continue
			}
			view.Options = append(view.Options, LifestyleOptionView{
				ID: o.ID, ChoiceID: investmentAction(env.Year, "set", g.ID+"."+o.ID), Title: o.Title, Text: o.Text,
				Selected: o == held, Effects: exactEffects(o.Effects), Cost: o.Cost, Return: o.Return, Spread: o.Spread, Every: o.Every,
			})
		}
		out = append(out, view)
	}
	return out
}

func (l *Life) setLifestyle(action, id string) ([]Entry, error) {
	groupID, optionID, ok := strings.Cut(id, ".")
	env := l.investmentEnv()
	for gi := range l.c.Investment.Lifestyle {
		g := &l.c.Investment.Lifestyle[gi]
		if !ok || g.ID != groupID {
			continue
		}
		o := g.Option(optionID)
		if o == nil || !o.Available(env) {
			break
		}
		if l.investment.lifestyle == nil {
			l.investment.lifestyle = make(map[string]string)
		}
		l.investment.lifestyle[g.ID] = o.ID
		return []Entry{{EventID: action, Title: g.Title, Text: g.Title + ": " + o.Title + ".", Kind: KindSystem, Tone: content.TonePlain}}, nil
	}
	return nil, fmt.Errorf("lifestyle setting %q is unavailable", id)
}

func (l *Life) autoSpends() []content.Spend {
	var out []content.Spend
	for _, def := range l.c.Investment.Spends {
		if def.AutoEvery > 0 {
			out = append(out, def)
		}
	}
	return out
}

func (l *Life) autoViews() []AutoView {
	env := l.investmentEnv()
	var out []AutoView
	for _, def := range l.autoSpends() {
		if !def.Available(env) {
			continue
		}
		out = append(out, AutoView{ID: def.ID, ChoiceID: investmentAction(env.Year, "auto", def.ID), Title: def.Title, Variant: def.Variant,
			Price: def.Price * l.market.medianIncome, Every: def.AutoEvery, On: l.investment.auto[def.ID]})
	}
	return out
}

func (l *Life) toggleAuto(action, id string) ([]Entry, error) {
	for _, def := range l.autoSpends() {
		if def.ID != id || !def.Available(l.investmentEnv()) {
			continue
		}
		if l.investment.auto == nil {
			l.investment.auto = make(map[string]bool)
		}
		on := !l.investment.auto[id]
		l.investment.auto[id] = on
		text := "Đã bật chi tiêu tự động: " + def.Title + "."
		if !on {
			text = "Đã tắt chi tiêu tự động: " + def.Title + "."
		}
		return []Entry{{EventID: action, Title: def.Title, Text: text, Kind: KindSystem, Tone: content.TonePlain}}, nil
	}
	return nil, fmt.Errorf("automatic spend %q is unavailable", id)
}

// advanceLifestyle applies the year of every setting: the return on the savings, the yearly cost, and the stat
// changes every few years. A child at home keeps no savings and pays nothing of its own.
// idleSavingsNudge tells a Life whose savings lie in cash or a plain deposit, at more than idleSavingsYears of the
// median income, that bonds or an index fund are on offer in "Lối sống" (2026-11-30 playtest: a founder kept 82,000
// idle for decades without knowing). At most once every idleNudgeEvery years, and only where a better option exists.
func (l *Life) idleSavingsNudge() (Entry, bool) {
	median := l.market.medianIncome
	if l.atHome() || median <= 0 || l.money.Savings < idleSavingsYears*median || l.year < l.investment.idleNudged+idleNudgeEvery {
		return Entry{}, false
	}
	env := l.envAt(l.year)
	for gi := range l.c.Investment.Lifestyle {
		g := &l.c.Investment.Lifestyle[gi]
		if g.ID != savingsGroup {
			continue
		}
		cur := l.lifestyleOption(g, env)
		if cur == nil || cur.Return > idleReturn {
			return Entry{}, false
		}
		for _, o := range g.Options {
			if o.Return > idleReturn && o.Available(env) {
				l.investment.idleNudged = l.year
				return Entry{EventID: "idle_savings", Kind: KindSystem, Tone: content.TonePlain,
					Text: "Tiền để dành của bạn đã nhiều mà gần như không sinh lời. Trong Lối sống, mục Giữ tiền ở, bạn có thể chuyển sang " +
						strings.ToLower(o.Title) + " để tiền tự lớn lên."}, true
			}
		}
	}
	return Entry{}, false
}

const (
	idleSavingsYears = 2.0   // savings above this many years of the median income count as idle
	idleNudgeEvery   = 10    // years between two nudges
	idleReturn       = 0.008 // a yearly real return at or below this is "almost nothing"
)

func (l *Life) advanceLifestyle() []Entry {
	groups := l.c.Investment.Lifestyle
	if len(groups) == 0 || l.atHome() {
		return nil
	}
	env := l.envAt(l.year)
	random := l.workRand(l.year, lifestyleStream)
	median := l.market.medianIncome
	age := l.Age()
	var entries []Entry
	for gi := range groups {
		g := &groups[gi]
		o := l.lifestyleOption(g, env)
		if o == nil {
			continue
		}
		if g.ID == savingsGroup && (o.Return != 0 || o.Spread != 0) {
			r := o.Return + o.Spread*(2*random.Float64()-1)
			if gain := l.money.Savings * r; l.money.Savings > 0 && gain != 0 {
				l.changeMoney(gain)
				if math.Abs(gain) >= 0.04*median {
					text, tone := "Khoản tiền để dành năm nay sinh lời.", content.ToneGood
					if gain < 0 {
						text, tone = "Khoản tiền để dành năm nay bị sụt giá.", content.ToneHard
					}
					entries = append(entries, Entry{EventID: "lifestyle_savings", Title: o.Title, Text: text, MoneyChange: gain, Kind: KindSystem, Tone: tone})
				}
			}
		}
		if g.ID == savingsGroup && !o.KeepsValue {
			if loss := l.cashLoss(l.year); loss > 0 && l.money.Savings > 0 {
				lost := l.money.Savings * loss
				l.changeMoney(-lost)
				entries = append(entries, Entry{EventID: "lifestyle_inflation", Title: o.Title, Text: "Giá cả tăng vọt, tiền mặt để dành của bạn mất giá nhanh. Vàng hay đô la giữ được giá hơn: bạn có thể đổi nơi giữ tiền trong mục Lối sống của Chi tiêu và đầu tư.", MoneyChange: -lost, Kind: KindSystem, Tone: content.ToneHard})
			}
		}
		l.money.YearlyIncome -= o.Cost * median
		if age%o.Every == 0 {
			for _, stat := range sortedKeys(o.Effects.Stats) {
				l.apply(stat, o.Effects.Stats[stat])
			}
		}
	}
	return entries
}

// cashLoss is the share of its value cash loses in a year: what the rise of the Territory's price level took
// away, in a crisis year only (the price rise reaches the threshold of the crisis rules, or a sustained run of
// high-inflation years does), and at most max_loss.
func (l *Life) cashLoss(year int) float64 {
	rules := l.c.Investment.Crisis
	if rules.Inflation <= 0 {
		return 0
	}
	rise := l.priceRise(year)
	if rise < rules.Inflation && !l.sustainedInflation(year) {
		return 0
	}
	return math.Min(rules.MaxLoss, rise/(1+rise))
}

// priceRise is the rise of the Territory's price level over the year.
func (l *Life) priceRise(year int) float64 {
	return l.terr.At(year).PriceLevel.V/l.terr.At(year-1).PriceLevel.V - 1
}

// sustainedInflation reports whether the price level rose by at least the sustained threshold in each of the
// last sustained.years years, this one included.
func (l *Life) sustainedInflation(year int) bool {
	s := l.c.Investment.Crisis.Sustained
	if s.Years == 0 {
		return false
	}
	for y := year - s.Years + 1; y <= year; y++ {
		if l.priceRise(y) < s.Inflation {
			return false
		}
	}
	return true
}

// advanceAutos takes the recurring spends that are due and affordable by the margin.
func (l *Life) advanceAutos() []Entry {
	if len(l.investment.auto) == 0 || l.atHome() {
		return nil
	}
	env := l.envAt(l.year)
	var entries []Entry
	for _, def := range l.autoSpends() {
		price := def.Price * l.market.medianIncome
		last, taken := l.investment.autoLast[def.ID]
		if !l.investment.auto[def.ID] || taken && l.year-last < def.AutoEvery || !def.Available(env) || def.LockedBy(env) != "" || !l.canSpend(def) ||
			l.spendCash(def) < autoSafety*price {
			continue
		}
		if l.investment.autoLast == nil {
			l.investment.autoLast = make(map[string]int)
		}
		l.investment.autoLast[def.ID] = l.year
		e := l.applySpend(investmentAction(l.year, "auto", def.ID), def)
		e.Kind, e.Tone, e.Title = KindSystem, content.TonePlain, def.Title
		e.Text = "Chi tiêu tự động: " + def.Title + "."
		entries = append(entries, e)
	}
	return entries
}

// exactEffects lists every stat change of a certain effect with its exact delta, strongest first. The direction
// carries the same sign and strength (±1 up to 2 points, ±2 beyond) for clients that only draw arrows.
func exactEffects(effects content.Effects) []ChoiceEffect {
	var out []ChoiceEffect
	for stat, d := range effects.Stats {
		if d == 0 {
			continue
		}
		dir := 1
		if d >= 3 || d <= -3 {
			dir = 2
		}
		if d < 0 {
			dir = -dir
		}
		out = append(out, ChoiceEffect{Key: stat, Direction: dir, Delta: d})
	}
	slices.SortFunc(out, func(a, b ChoiceEffect) int {
		if x, y := abs(a.Delta), abs(b.Delta); x != y {
			return y - x
		}
		return strings.Compare(a.Key, b.Key)
	})
	return out
}
