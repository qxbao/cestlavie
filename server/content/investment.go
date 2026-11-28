package content

import (
	"fmt"
	"math"
	"regexp"
	"slices"

	"github.com/expr-lang/expr/vm"
)

// Investment holds the authored Life economy catalogues.
type Investment struct {
	Assets     []Asset    `yaml:"assets"`
	Businesses []Business `yaml:"businesses"`
	Spends     []Spend    `yaml:"spends"`
	Hobbies    []Hobby    `yaml:"hobbies"`
	Habits     []Habit    `yaml:"habits"`
}

// Asset prices and annual cash flows are in years of Territory-year median income, except traded goods
// (vehicles), which cost the same real amount everywhere: real_price and real_upkeep in today's dollars.
type Asset struct {
	ID         string  `yaml:"id"`
	Title      string  `yaml:"title"`
	Price      float64 `yaml:"price"`
	RealPrice  float64 `yaml:"real_price"`
	Yield      float64 `yaml:"yield"`
	Upkeep     float64 `yaml:"upkeep"`
	RealUpkeep float64 `yaml:"real_upkeep"`
	Transport  string  `yaml:"transport"`
	Effects    Effects `yaml:"effects"`
	When       string  `yaml:"when"`
	when       *vm.Program
}

// PriceAt returns the asset's price in real money for a Territory-year median income.
func (a Asset) PriceAt(medianIncome float64) float64 {
	if a.RealPrice > 0 {
		return a.RealPrice
	}
	return a.Price * medianIncome
}

func (a Asset) Available(env Env) bool { return matches(a.when, env) }

type Business struct {
	Scene  []string `yaml:"scene"`
	ID     string   `yaml:"id"`
	Title  string   `yaml:"title"`
	Text   string   `yaml:"text"`
	Status string   `yaml:"status"`
	Price  float64  `yaml:"price"`
	Return float64  `yaml:"return"`
	Dark   bool     `yaml:"dark"`
	Risk   string   `yaml:"risk"`
	When   string   `yaml:"when"`
	when   *vm.Program
}

func (b Business) Available(env Env) bool { return matches(b.when, env) }

type Spend struct {
	Scene      []string `yaml:"scene"`
	ID         string   `yaml:"id"`
	Title      string   `yaml:"title"`
	Text       string   `yaml:"text"`
	Status     string   `yaml:"status"`
	When       string   `yaml:"when"`
	Price      float64  `yaml:"price"`
	Dark       bool     `yaml:"dark"`
	Risk       string   `yaml:"risk"`
	Effects    Effects  `yaml:"effects"`
	Deed       string   `yaml:"deed"`
	Hobby      string   `yaml:"hobby"`
	Habit      string   `yaml:"habit"`
	MaxPerYear int      `yaml:"max_per_year"`
	MoveTo     string   `yaml:"move_to"`
	// Residence moves the Life within its Territory: "urban" or "rural" (the spend is hidden while it already lives so).
	Residence string `yaml:"residence"`
	// Plan schedules a card for a later year (a row that promises "next year there will be a card").
	Plan *PlanHook `yaml:"plan"`
	when *vm.Program
}

func (s Spend) Available(env Env) bool { return matches(s.when, env) }

type Hobby struct {
	ID       string `yaml:"id"`
	Title    string `yaml:"title"`
	MaxLevel int    `yaml:"max_level"`
}

type Habit struct {
	ID            string  `yaml:"id"`
	Title         string  `yaml:"title"`
	Cost          float64 `yaml:"cost"`
	HealthCost    int     `yaml:"health_cost"`
	AddictionRisk float64 `yaml:"addiction_risk"`
	Quit          Quit    `yaml:"quit"`
}

type Quit struct {
	Scene  []string `yaml:"scene"`
	ID     string   `yaml:"id"`
	Title  string   `yaml:"title"`
	Text   string   `yaml:"text"`
	Status string   `yaml:"status"`
}

func (b *Bundle) loadInvestment(raw []byte, bad func(error)) {
	if raw == nil {
		return
	}
	if err := decode(raw, &b.Investment); err != nil {
		bad(err)
		return
	}
	ids := map[string]bool{}
	checkID := func(kind, id, title string) {
		if !investmentID.MatchString(id) || ids[kind+":"+id] || title == "" {
			bad(fmt.Errorf("%s %q needs a unique slug and a title", kind, id))
		}
		ids[kind+":"+id] = true
	}
	checkCard := func(kind, id, title, text, status string, scene []string) {
		checkID(kind, id, title)
		if text == "" || !ValidStatus(status) {
			bad(fmt.Errorf("%s %q needs card text and a valid status", kind, id))
		}
		if len(scene) == 0 {
			bad(fmt.Errorf("%s %q needs scene tags", kind, id))
		}
		for _, err := range b.checkSceneTags(kind+" "+id, scene) {
			bad(err)
		}
	}
	checkEffects := func(kind, id string, effects Effects) {
		for stat := range effects.Stats {
			if !validStat(stat) {
				bad(fmt.Errorf("%s %q: unknown stat %q", kind, id, stat))
			}
		}
	}
	for i := range b.Investment.Assets {
		asset := &b.Investment.Assets[i]
		checkID("asset", asset.ID, asset.Title)
		traded := asset.RealPrice != 0 || asset.RealUpkeep != 0
		if traded && (asset.Price != 0 || asset.Upkeep != 0 || !positiveFinite(asset.RealPrice) || !nonnegativeFinite(asset.RealUpkeep)) ||
			!traded && (!positiveFinite(asset.Price) || !nonnegativeFinite(asset.Upkeep)) || !nonnegativeFinite(asset.Yield) {
			bad(fmt.Errorf("asset %q needs a positive price (or real_price, with real_upkeep instead of upkeep) and nonnegative yield and upkeep", asset.ID))
		}
		checkEffects("asset", asset.ID, asset.Effects)
		asset.when = investmentCondition("asset", asset.ID, asset.When, bad)
	}
	var darkBusinesses int
	for i := range b.Investment.Businesses {
		business := &b.Investment.Businesses[i]
		checkCard("business", business.ID, business.Title, business.Text, business.Status, business.Scene)
		if !positiveFinite(business.Price) || !positiveFinite(business.Return) {
			bad(fmt.Errorf("business %q needs positive capital and return", business.ID))
		}
		if !investmentRisk(business.Dark, business.Risk) {
			bad(fmt.Errorf("business %q needs a valid risk", business.ID))
		}
		if business.Dark {
			darkBusinesses++
		}
		business.when = investmentCondition("business", business.ID, business.When, bad)
	}
	if n := len(b.Investment.Businesses); n < 20 || n > 30 || darkBusinesses == 0 || darkBusinesses == n {
		bad(fmt.Errorf("businesses need 20–30 kinds with both bright and dark entries"))
	}
	for _, hobby := range b.Investment.Hobbies {
		checkID("hobby", hobby.ID, hobby.Title)
		if hobby.MaxLevel < 1 {
			bad(fmt.Errorf("hobby %q needs a positive max_level", hobby.ID))
		}
	}
	for _, habit := range b.Investment.Habits {
		checkID("habit", habit.ID, habit.Title)
		checkCard("quitting card", habit.Quit.ID, habit.Quit.Title, habit.Quit.Text, habit.Quit.Status, habit.Quit.Scene)
		if !positiveFinite(habit.Cost) || habit.HealthCost <= 0 {
			bad(fmt.Errorf("habit %q needs positive Money and Health costs", habit.ID))
		}
		if !(habit.AddictionRisk > 0 && habit.AddictionRisk <= 1) {
			bad(fmt.Errorf("habit %q needs addiction_risk in (0,1]", habit.ID))
		}
	}
	if len(b.Investment.Assets) == 0 || len(b.Investment.Hobbies) == 0 {
		bad(fmt.Errorf("investment catalogues need Assets and Hobbies"))
	}
	for i := range b.Investment.Spends {
		spend := &b.Investment.Spends[i]
		checkCard("spend", spend.ID, spend.Title, spend.Text, spend.Status, spend.Scene)
		checkEffects("spend", spend.ID, spend.Effects)
		if !nonnegativeFinite(spend.Price) || spend.MaxPerYear < 1 || !investmentRisk(spend.Dark, spend.Risk) {
			bad(fmt.Errorf("spend %q needs a nonnegative price, positive max_per_year and valid risk", spend.ID))
		}
		if spend.Habit != "" && !ids["habit:"+spend.Habit] {
			bad(fmt.Errorf("spend %q: broken reference habit=%q", spend.ID, spend.Habit))
		}
		if spend.Hobby != "" && !ids["hobby:"+spend.Hobby] {
			bad(fmt.Errorf("spend %q: broken reference hobby=%q", spend.ID, spend.Hobby))
		}
		if spend.Deed != "" && !slices.Contains(b.Life.Deeds, spend.Deed) {
			bad(fmt.Errorf("spend %q: unknown deed %q", spend.ID, spend.Deed))
		}
		if spend.MoveTo != "" && b.World.Territory(spend.MoveTo) == nil {
			bad(fmt.Errorf("spend %q: unknown destination Territory %q", spend.ID, spend.MoveTo))
		}
		if spend.Residence != "" && spend.Residence != "urban" && spend.Residence != "rural" {
			bad(fmt.Errorf("spend %q: residence must be urban or rural", spend.ID))
		}
		spend.when = investmentCondition("spend", spend.ID, spend.When, bad)
	}
	for _, required := range []string{"tobacco", "alcohol", "opium", "gambling"} {
		if !ids["habit:"+required] {
			bad(fmt.Errorf("missing Habit %q", required))
		} else if !slices.ContainsFunc(b.Investment.Spends, func(spend Spend) bool { return spend.Habit == required }) {
			bad(fmt.Errorf("Habit %q needs a spending option that grants it", required))
		}
	}
	if b.World == nil {
		return
	}
	for _, territory := range b.World.Territories {
		if len(territory.years) == 0 || len(territory.Polities) == 0 {
			continue // loadWorld already reported the invalid Territory
		}
		for year := b.World.From; year <= b.World.To; year++ {
			y := territory.At(year)
			env := Env{Age: 30, Year: year, Territory: territory.ID, Polity: territory.PolityAt(year).ID, GDP: y.GDP / 1000, Gini: y.Gini}
			if !b.Investment.hasSpendCoverage(env) {
				bad(fmt.Errorf("both bright and dark spending options are required in %s in %d", territory.ID, year))
				return
			}
		}
	}
}

var investmentID = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func nonnegativeFinite(value float64) bool { return value >= 0 && !math.IsInf(value, 0) }

func investmentRisk(dark bool, risk string) bool {
	switch risk {
	case "low", "medium", "high", "reckless":
		return true
	default:
		return !dark && risk == ""
	}
}

func investmentCondition(kind, id, when string, bad func(error)) *vm.Program {
	return compileEnv(when, func(err error) { bad(fmt.Errorf("%s %q when expression: %w", kind, id, err)) })
}

func (i Investment) hasSpendCoverage(env Env) bool {
	var bright, dark bool
	for _, spend := range i.Spends {
		if spend.Available(env) {
			bright = bright || !spend.Dark
			dark = dark || spend.Dark
			if bright && dark {
				return true
			}
		}
	}
	return false
}

// checkSpendHooks validates what a spending option reads and schedules; it runs once the events are loaded.
func (b *Bundle) checkSpendHooks(add func(file string, err error)) {
	for _, spend := range b.Investment.Spends {
		for _, err := range b.checkFactRefs(fmt.Sprintf("spend %q when", spend.ID), spend.When) {
			add("investment.yml", err)
		}
		for _, err := range b.checkPlanHook(fmt.Sprintf("spend %q", spend.ID), spend.Plan) {
			add("investment.yml", err)
		}
	}
}
