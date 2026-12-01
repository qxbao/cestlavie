package content

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/expr-lang/expr/vm"
)

// Investment holds the authored Life economy catalogues.
type Investment struct {
	Assets     []Asset    `yaml:"assets"`
	Businesses []Business `yaml:"businesses"`
	Spends     []Spend    `yaml:"spends"`
	Hobbies    []Hobby    `yaml:"hobbies"`
	Habits     []Habit    `yaml:"habits"`
	// SpendGroups name the rows of Spend & invest that offer variants (a trip with whom, gear per hobby).
	SpendGroups []SpendGroup `yaml:"spend_groups"`
	// Lifestyle are the settings applied every year (where savings are kept, gift-giving, insurance, diet).
	Lifestyle []LifestyleGroup `yaml:"lifestyle"`
	// BusinessBans lists the years private business was banned (socialist states); bright types are not offered then.
	BusinessBans []BusinessBan `yaml:"business_bans"`
	// CapitalMarkets lists the years a Territory had investors for Ventures, with the depth of that market (0 to 1).
	CapitalMarkets []CapitalMarket `yaml:"capital_markets"`
	// BusinessRules tune how a Business runs (Cơ nghiệp, ADR 0012).
	BusinessRules BusinessRules `yaml:"business_rules"`
	// Crisis says when cash loses value (ADR 0013, decision 5); the zero value turns it off.
	Crisis CrisisRules `yaml:"crisis"`
	// AssetSale is the player's own sale of an asset it holds (a distress sale under debt is debt.yml's).
	AssetSale AssetSale `yaml:"asset_sale"`
}

// AssetSale prices a voluntary asset sale: Rate of the asset's value comes back as cash. Title names the row
// ("{asset}" is the asset's title in lower case) and Text the ledger line.
type AssetSale struct {
	Rate  float64 `yaml:"rate"`
	Title string  `yaml:"title"`
	Text  string  `yaml:"text"`
}

// CrisisRules define a currency or inflation crisis year: the Territory's price level rose by at least Inflation
// over the year, or by at least Sustained.Inflation in each of the last Sustained.Years years (this one included),
// and cash savings (not gold, dollars, shares or property) then lose the share of their value the price rise took
// away, at most MaxLoss of it.
type CrisisRules struct {
	Inflation float64            `yaml:"inflation"`
	MaxLoss   float64            `yaml:"max_loss"`
	Sustained SustainedInflation `yaml:"sustained"`
}

// SustainedInflation is a run of high-inflation years that counts as a crisis although no single year reaches the
// crisis threshold (India 1941–44); the zero value turns it off.
type SustainedInflation struct {
	Inflation float64 `yaml:"inflation"`
	Years     int     `yaml:"years"`
}

// OpenBlockedText says why a `business: {open}` hook opened nothing: the Life already runs as many businesses as
// it may (Full), private business is banned there and then (Banned), or the business cannot open for another
// reason (Other: it is already held, or its conditions do not hold). An empty text adds no line.
type OpenBlockedText struct {
	Full   string `yaml:"full"`
	Banned string `yaml:"banned"`
	Other  string `yaml:"other"`
}

// BusinessBan is a span of years in which private business was banned in some Territories; only the black market
// (a dark business) still runs there.
type BusinessBan struct {
	Territories []string `yaml:"territories"`
	From        int      `yaml:"from"`
	To          int      `yaml:"to"` // the last year of the ban
	Note        string   `yaml:"note"`
}

// CapitalMarket is a span of years in which a Territory had a capital market of the given depth (ADR 0021).
type CapitalMarket struct {
	Territories []string `yaml:"territories"`
	From        int      `yaml:"from"`
	To          int      `yaml:"to"` // 0: still open
	Depth       float64  `yaml:"depth"`
	Note        string   `yaml:"note"`
}

// MarketDepth is the depth of the Territory's capital market in the year, 0 when it has none.
func (i Investment) MarketDepth(territory string, year int) float64 {
	for _, m := range i.CapitalMarkets {
		if year >= m.From && (m.To == 0 || year <= m.To) && slices.Contains(m.Territories, territory) {
			return m.Depth
		}
	}
	return 0
}

// PrivateBanned reports whether a bright private business is banned in the Territory in the year.
func (i Investment) PrivateBanned(territory string, year int) bool {
	for _, ban := range i.BusinessBans {
		if year >= ban.From && year <= ban.To && slices.Contains(ban.Territories, territory) {
			return true
		}
	}
	return false
}

// SpendGroup is one grouped row: its title and the line under it. Spends join it with `group` and a `variant`.
type SpendGroup struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
	Text  string `yaml:"text"`
}

// LifestyleGroup is a single-choice setting. The chosen option applies every year: a real return on the savings
// (spread is the half-width of a uniform swing around it), a yearly cost in years of median income, and stat
// changes every `every` years.
type LifestyleGroup struct {
	ID      string            `yaml:"id"`
	Title   string            `yaml:"title"`
	Text    string            `yaml:"text"`
	Default string            `yaml:"default"`
	Options []LifestyleOption `yaml:"options"`
}

type LifestyleOption struct {
	ID     string  `yaml:"id"`
	Title  string  `yaml:"title"`
	Text   string  `yaml:"text"`
	When   string  `yaml:"when"`
	Return float64 `yaml:"return"`
	Spread float64 `yaml:"spread"`
	Cost   float64 `yaml:"cost"`
	// KeepsValue (savings group): the holding keeps its value in a crisis year (gold, dollars, shares, property).
	KeepsValue bool    `yaml:"keeps_value"`
	Effects    Effects `yaml:"effects"`
	Every      int     `yaml:"every"`
	when       *vm.Program
}

func (o LifestyleOption) Available(env Env) bool { return matches(o.when, env) }

// Option returns the group's option with the id (nil if none).
func (g LifestyleGroup) Option(id string) *LifestyleOption {
	for i := range g.Options {
		if g.Options[i].ID == id {
			return &g.Options[i]
		}
	}
	return nil
}

// BusinessRules are the numbers every Business type shares. Multipliers and cuts apply to a type's own
// closure risk and profit quality; money is in years of the Territory-year's median income.
type BusinessRules struct {
	MaxStakes        int     `yaml:"max_stakes"`         // businesses held at once
	LeadingScale     float64 `yaml:"leading_scale"`      // the Scale of a leading firm, which no recession closes
	FirstYearClosure float64 `yaml:"first_year_closure"` // closure multiplier in the first year
	RecessionClosure float64 `yaml:"recession_closure"`  // closure multiplier in a recession, but for a leading firm
	LeadingClosure   float64 `yaml:"leading_closure"`    // closure multiplier of a leading firm
	RecessionDrop    float64 `yaml:"recession_drop"`     // a fall of GDP per person (share) that counts as a recession
	ExperienceYears  int     `yaml:"experience_years"`   // years in the trade that give the full benefit
	ExperienceCut    float64 `yaml:"experience_cut"`     // the most that experience takes off the closure risk
	SkillCut         float64 `yaml:"skill_cut"`          // the most the commerce Skill takes off
	EducationCut     float64 `yaml:"education_cut"`      // the most Knowledge takes off (and the least it adds)
	StaffWage        float64 `yaml:"staff_wage"`         // yearly pay of one worker
	StaffCapacity    float64 `yaml:"staff_capacity"`     // the capacity one worker adds, 1 being the owner full time
	StaffPerScale    float64 `yaml:"staff_per_scale"`    // workers per unit of Scale above 1 (a one-person shop is 1)
	HireScale        float64 `yaml:"hire_scale"`         // the opening Scale of a business that hires at once
	PartTime         float64 `yaml:"part_time"`          // the capacity of an owner who also holds a job
	SellRate         float64 `yaml:"sell_rate"`          // the share of its value a sale brings
	CloseRecovery    float64 `yaml:"close_recovery"`     // the share of its value a closure gives back
	// A one-person shop of the first size has no buyer for the business itself: a sale brings only its fittings and
	// stock, SmallSaleRate of the value (at most SellRate), with SmallSaleTitle on the sell action.
	SmallSaleRate  float64 `yaml:"small_sale_rate"`
	SmallSaleTitle string  `yaml:"small_sale_title"`
	SmallSaleText  string  `yaml:"small_sale_text"` // {title} is the business
	// OpenBlocked is the line added to an outcome whose `business: {open}` hook cannot open the business.
	OpenBlocked   OpenBlockedText `yaml:"open_blocked"`
	BorrowRatio   float64         `yaml:"borrow_ratio"`    // the share of its value that can be borrowed against it
	RaidHeat      float64         `yaml:"raid_heat"`       // raid risk added by each Heat point of a dark business
	OfferSize     int             `yaml:"offer_size"`      // how many types the offer card lists
	DarkOfferHeat int             `yaml:"dark_offer_heat"` // Heat or Underworld ties that bring dark types onto the card
	Stages        []BusinessStage `yaml:"stages"`          // the display bands of Scale, smallest first
	// Mở rộng costs ExpandCost of the valuation and multiplies Scale by ExpandFactor, once a year; with
	// ExpandShortfall it grows only half the step. Thu hẹp divides Scale by ExpandFactor (never below 1) and brings
	// back ShrinkRecovery of the value let go; the next closure roll is multiplied by ShrinkClosure. A failed closure
	// roll of a business of at least ShrinkFrom shrinks it (losing that part at CloseRecovery) instead of closing it.
	ExpandFactor    float64 `yaml:"expand_factor"`
	ExpandCost      float64 `yaml:"expand_cost"`
	ExpandShortfall float64 `yaml:"expand_shortfall"`
	ShrinkRecovery  float64 `yaml:"shrink_recovery"`
	ShrinkClosure   float64 `yaml:"shrink_closure"`
	ShrinkFrom      float64 `yaml:"shrink_from"`
	// ExpandRefund is the share of an expansion paid the year before that a closure gives back.
	ExpandRefund float64 `yaml:"expand_refund"`
	// ProfitMultiple values a business at its average profit times this (a type may set its own `multiple`); the
	// valuation never falls below the money put into it (its book).
	ProfitMultiple float64 `yaml:"profit_multiple"`
	// ProfitSmoothing is the weight of a year's profit in the average a valuation reads (the rest is the old average),
	// so one bad year does not sink a large firm. ScaleValue floors the valuation at Scale x the type's opening price
	// x ScaleValue. From Scale LimitedFrom a business is a company: its losses come out of its own money (its fund,
	// then its book), never the owner's pocket.
	ProfitSmoothing float64 `yaml:"profit_smoothing"`
	ScaleValue      float64 `yaml:"scale_value"`
	LimitedFrom     float64 `yaml:"limited_from"`
	// ExpandMax is the Scale beyond which Mở rộng is closed: past it a business grows only by a Venture's leaps and
	// Funding rounds (expansion pays back within a few years, so without a ceiling savings would compound for ever).
	ExpandMax float64 `yaml:"expand_max"`
	// Lines of the Cơ nghiệp card and ledger: {title} is the business.
	Expanded      []string      `yaml:"expanded"`       // Mở rộng went through
	ExpandedShort []string      `yaml:"expanded_short"` // Mở rộng grew only half the step
	Shrunk        []string      `yaml:"shrunk"`         // the player's Thu hẹp
	ForcedShrink  []string      `yaml:"forced_shrink"`  // a failed roll shrank a large business
	ClosedAfter   ClosedLines   `yaml:"closed_after"`   // a closure past the first year, by last year's result
	RefundText    string        `yaml:"refund_text"`    // added to a closure that gives back part of an expansion
	Locked        BusinessLocks `yaml:"locked"`         // why an action of the Cơ nghiệp card cannot be used now
	Venture       VentureRules  `yaml:"venture"`
	Manager       ManagerRules  `yaml:"manager"`
	// Founder is the Renown a Life gains, once per business, when the business it founded first reaches Scale (the
	// Tập đoàn band): its name enters the history of its trade (the Legacy historical mark reads Renown).
	Founder          FounderRules `yaml:"founder"`
	GoodYear         []string     `yaml:"good_year"` // yearly lines; {title} is the business
	HardYear         []string     `yaml:"hard_year"`
	FirstYearFailure []string     `yaml:"first_year_failure"`
	// A business past its first year is not closed at once by the yearly closure roll: the first failed roll puts it
	// in trouble (Trouble, a warning line) and only a second one in a row closes it. Last year's result scales the
	// roll: GoodYearClosure after a good year, HardYearClosure after a hard one.
	GoodYearClosure float64  `yaml:"good_year_closure"`
	HardYearClosure float64  `yaml:"hard_year_closure"`
	Trouble         []string `yaml:"trouble"`   // {title} is the business
	Recovered       []string `yaml:"recovered"` // the trouble passed
	// Failure is what a failed business leaves behind: the debts of a shop and the bankruptcy of a company.
	Failure BusinessFailure `yaml:"failure"`
	// Layoff is the staff cut a recession forces on a business of at least ShrinkFrom.
	Layoff BusinessLayoff `yaml:"layoff"`
}

// BusinessFailure: a shop below LimitedFrom that closes on a failed roll leaves its owner owing Debt x its Scale x
// its type's opening price (suppliers, rent, wages), with DebtText. A business of at least ShrinkFrom shrinks on a
// first failed roll and is in trouble; a second failed roll in a row is a bankruptcy (Bankrupt lines): a company
// (from LimitedFrom) goes to its creditors with nothing back, a smaller one closes with its shop debts.
type BusinessFailure struct {
	Debt     float64  `yaml:"debt"`
	DebtText string   `yaml:"debt_text"`
	Bankrupt []string `yaml:"bankrupt"` // {title} is the business
}

// BusinessLayoff: in a recession a business of at least ShrinkFrom that is not a leading firm lays off staff
// (shrinks by the expansion factor) with these Odds a year.
type BusinessLayoff struct {
	Odds  float64  `yaml:"odds"`
	Lines []string `yaml:"lines"` // {title} is the business
}

// FounderRules: the Renown of a founder whose business reaches Scale, with its ledger line ({title}).
type FounderRules struct {
	Scale  float64 `yaml:"scale"`
	Renown int     `yaml:"renown"`
	Line   string  `yaml:"line"`
}

// VentureRules are the numbers of a Venture (growth: venture): its yearly leaps and its Funding rounds.
type VentureRules struct {
	// Leaps are tried in order each year that does not fail; the first that hits multiplies Scale. The odds are scaled
	// by the capital market's depth, or by NoMarketDepth without one.
	Leaps         []VentureLeap `yaml:"leaps"`
	NoMarketDepth float64       `yaml:"no_market_depth"`
	RecessionLeap float64       `yaml:"recession_leap"` // the leap odds are x this in a recession
	// RecessionMultiple scales a Venture's valuation multiple in a recession; without a capital market the multiple is
	// that of any business (profit_multiple), and between the two it follows the market's depth.
	RecessionMultiple float64 `yaml:"recession_multiple"`
	// A Funding round is offered after a leap or a good year with RoundOdds x depth (x RecessionRound in a recession)
	// while the Owner share is at least MinShare. Investors take RoundShare at RoundPremium over the valuation; the
	// money goes into the business (its fund), multiplies Scale by RoundGrowth and sets a mark on the valuation that
	// loses RoundDecay a year. While the fund lasts it pays the losses and the closure risk is x RunwayClosure.
	RoundOdds      float64  `yaml:"round_odds"`
	RecessionRound float64  `yaml:"recession_round"`
	MinShare       float64  `yaml:"min_share"`
	RoundShare     float64  `yaml:"round_share"`
	RoundPremium   float64  `yaml:"round_premium"`
	RoundGrowth    float64  `yaml:"round_growth"`
	RoundDecay     float64  `yaml:"round_decay"`
	RunwayClosure  float64  `yaml:"runway_closure"`
	Leaped         []string `yaml:"leaped"`   // ledger line of a leap; {title} is the business
	Accepted       []string `yaml:"accepted"` // ledger line of a round taken
}

// VentureLeap is one rung of a Venture's yearly leap: the odds and the Scale factor.
type VentureLeap struct {
	Odds   float64 `yaml:"odds"`
	Factor float64 `yaml:"factor"`
}

// ManagerRules are a hired manager's terms: the manager runs the business full time for Fee of its profit, at a
// quality lower by QualityCut than the owner's.
type ManagerRules struct {
	Fee        float64 `yaml:"fee"`
	QualityCut float64 `yaml:"quality_cut"`
	Hired      string  `yaml:"hired"`    // ledger line; {title} is the business
	Returned   string  `yaml:"returned"` // the owner runs it again
	// Abroad is the line of a move that leaves a managed business behind, still the Life's ({title} is the business).
	Abroad string `yaml:"abroad"`
}

// BusinessStage names the Scale band that starts at From.
type BusinessStage struct {
	From float64 `yaml:"from"`
	Name string  `yaml:"name"`
}

// ClosedLines are the closing lines of a business past its first year, by last year's result; each names a cause.
type ClosedLines struct {
	Good  []string `yaml:"good"`
	Hard  []string `yaml:"hard"`
	Plain []string `yaml:"plain"`
}

// BusinessLocks are the one-line reasons shown under a locked action (and under the plan row at the cap).
type BusinessLocks struct {
	ScaledThisYear string `yaml:"scaled_this_year"`
	TooLarge       string `yaml:"too_large"` // at expand_max
	NoSavings      string `yaml:"no_savings"`
	Smallest       string `yaml:"smallest"`
	Pledged        string `yaml:"pledged"`
	NoLender       string `yaml:"no_lender"`
	InDebt         string `yaml:"in_debt"` // another loan is still owed: one pledge at a time
	StakesFull     string `yaml:"stakes_full"`
	FarAway        string `yaml:"far_away"` // a managed business in a Territory the owner has left
}

// Asset prices and annual cash flows are in years of Territory-year median income, except traded goods
// (vehicles), which cost the same real amount everywhere: real_price and real_upkeep in today's dollars.
type Asset struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
	// Hint is a line of the content's own under the row, after what the engine says of its returns.
	Hint       string  `yaml:"hint"`
	Price      float64 `yaml:"price"`
	RealPrice  float64 `yaml:"real_price"`
	Yield      float64 `yaml:"yield"`
	Upkeep     float64 `yaml:"upkeep"`
	RealUpkeep float64 `yaml:"real_upkeep"`
	Transport  string  `yaml:"transport"`
	Credit     bool    `yaml:"credit"` // also offered on credit (a loan from the lender of the time)
	// Appreciates keeps a held asset at its price of the year (Price × the median income): land and houses follow
	// incomes, instead of staying at the price paid for decades.
	Appreciates bool    `yaml:"appreciates"`
	Effects     Effects `yaml:"effects"`
	When        string  `yaml:"when"`
	when        *vm.Program
}

// PriceAt returns the asset's price in real money for a Territory-year median income.
func (a Asset) PriceAt(medianIncome float64) float64 {
	if a.RealPrice > 0 {
		return a.RealPrice
	}
	return a.Price * medianIncome
}

func (a Asset) Available(env Env) bool { return matches(a.when, env) }

// Business is a type of Cơ nghiệp. Price is the capital (years of median income). Profit is the yearly profit of one
// unit of capacity in the worst and in the best year. Closure is the yearly risk of closing before the
// adjustments of BusinessRules; Raid is the same for a dark business seized by the authorities.
type Business struct {
	Scene   []string  `yaml:"scene"`
	ID      string    `yaml:"id"`
	Title   string    `yaml:"title"`
	Text    string    `yaml:"text"`
	Status  string    `yaml:"status"`
	Price   float64   `yaml:"price"`
	Profit  []float64 `yaml:"profit"`
	Closure float64   `yaml:"closure"`
	Raid    float64   `yaml:"raid"`
	// Multiple is the valuation multiple of the type's average profit (0: business_rules.profit_multiple).
	Multiple float64 `yaml:"multiple"`
	Growth   string  `yaml:"growth"` // "venture" for a Venture (ADR 0021); empty or "steady" otherwise
	// GoodYear and HardYear replace business_rules' yearly lines for this type (a software firm buys no raw material).
	GoodYear []string `yaml:"good_year"`
	HardYear []string `yaml:"hard_year"`
	Dark     bool     `yaml:"dark"`
	Risk     string   `yaml:"risk"`
	When     string   `yaml:"when"`
	// Trade lists the Occupations whose years count as experience here; NeedYears of them are required before the
	// type is offered (0 = open to anyone). Credentials held lower the risk and, with NeedCredential, open the type.
	Trade          []string `yaml:"trades"`
	NeedYears      int      `yaml:"need_years"`
	Credentials    []string `yaml:"credentials"`
	NeedCredential bool     `yaml:"need_credential"`
	when           *vm.Program
}

func (b Business) Available(env Env) bool { return matches(b.when, env) }

// Venture reports whether the type is a Venture: it can leap in Scale and take Funding rounds.
func (b Business) Venture() bool { return b.Growth == "venture" }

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
	// Excludes lists spends that cannot be taken in the same year as this one, either way round (lying low and
	// collecting protection money in one year, 2026-11-30 playtest).
	Excludes []string `yaml:"excludes"`
	// Group and Variant fold rows into one row with a pill per variant; Hint is the line under the row's title.
	Group   string `yaml:"group"`
	Variant string `yaml:"variant"`
	Hint    string `yaml:"hint"`
	// AutoEvery makes the spend one the player can set to repeat every that many years (0 = never).
	AutoEvery int    `yaml:"auto_every"`
	MoveTo    string `yaml:"move_to"`
	// Confirm asks for a second press before the spend goes through: a row that cannot be taken back (a move, a
	// divorce filing).
	Confirm bool `yaml:"confirm"`
	// Residence moves the Life within its Territory: "urban" or "rural" (the spend is hidden while it already lives so).
	Residence string `yaml:"residence"`
	// Plan schedules a card for a later year (a row that promises "next year there will be a card").
	Plan *PlanHook `yaml:"plan"`
	// VisitHome makes the row a trip home of a Life living away (ADR 0032); Facts sets and clears Life facts (a
	// return home for good leaves the emigrant's facts behind). A row that goes home (VisitHome, or move_to: origin)
	// is locked with the closure's why while the way home is shut.
	VisitHome bool      `yaml:"visit_home"`
	Facts     *FactHook `yaml:"facts"`
	// JobSearch makes the row start the job search, the same as the "Tìm việc" button (job_search in occupations.yml).
	JobSearch bool `yaml:"job_search"`
	// Household marks a spend asked of the parents (ADR 0011): while the Life lives at home the household pays it, and
	// the row is affordable only when the household's wealth covers the price, so what a child can have follows the
	// family's means. After leaving home the Life pays it like any other spend.
	Household bool `yaml:"household"`
	// Locked keeps an available row on screen but closed, with the first matching reason: the player learns why it
	// cannot be taken instead of seeing it vanish (a work visa forbids starting a business).
	Locked  []SpendLock `yaml:"locked"`
	when    *vm.Program
	confine confinement // the confinement conditions its `when` reads (ADR 0015)
}

// SpendLock closes a spend row while When holds; Why is the line shown on it.
type SpendLock struct {
	When string `yaml:"when"`
	Why  string `yaml:"why"`
	when *vm.Program
}

func (s Spend) Available(env Env) bool { return matches(s.when, env) }

// LockedBy is the reason the row is closed now, or "".
func (s Spend) LockedBy(env Env) string {
	for _, l := range s.Locked {
		if matches(l.when, env) {
			return l.Why
		}
	}
	return ""
}

// OpenIn reports whether a Life confined to place ("" when free) may take the spend: like the draw, a confined Life
// gets only the rows whose `when` names its place (ADR 0015).
func (s Spend) OpenIn(place string) bool { return s.confine.reads(place) }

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
	if a := b.Investment.AssetSale; len(b.Investment.Assets) > 0 && (!(a.Rate > 0 && a.Rate <= 1) || a.Title == "" || a.Text == "") {
		bad(fmt.Errorf("asset_sale needs a rate in (0, 1], a title and a text"))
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
		if !positiveFinite(business.Price) {
			bad(fmt.Errorf("business %q needs positive capital", business.ID))
		}
		if business.Multiple < 0 {
			bad(fmt.Errorf("business %q: multiple must not be negative", business.ID))
		}
		if business.Growth != "" && business.Growth != "steady" && business.Growth != "venture" || business.Venture() && business.Dark {
			bad(fmt.Errorf("business %q: growth is steady or venture, and a dark business is never a Venture", business.ID))
		}
		if len(business.Profit) != 2 || !(business.Profit[0] < business.Profit[1]) || business.Profit[1] <= 0 ||
			!(0 < business.Closure && business.Closure < 1) || !(0 <= business.Raid && business.Raid < 1) ||
			business.Raid > 0 && !business.Dark {
			bad(fmt.Errorf("business %q needs profit [worst, best] with a positive best, a closure risk in (0,1) and a raid risk only if dark", business.ID))
		}
		if business.NeedYears < 0 || business.NeedYears > 0 && len(business.Trade) == 0 || business.NeedCredential && len(business.Credentials) == 0 {
			bad(fmt.Errorf("business %q: need_years needs a trade and need_credential needs credentials", business.ID))
		}
		if !investmentRisk(business.Dark, business.Risk) {
			bad(fmt.Errorf("business %q needs a valid risk", business.ID))
		}
		for _, id := range business.Trade {
			if len(b.occupations) > 0 && b.Occupation(id) == nil {
				bad(fmt.Errorf("business %q: broken reference trade=%q", business.ID, id))
			}
		}
		for _, id := range business.Credentials {
			if b.Credential(id) == nil {
				bad(fmt.Errorf("business %q: broken reference credentials=%q", business.ID, id))
			}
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
	for _, group := range b.Investment.SpendGroups {
		checkID("group", group.ID, group.Title)
		ids["group:"+group.ID] = true
		if group.Text == "" {
			bad(fmt.Errorf("spend group %q needs text", group.ID))
		}
	}
	for i := range b.Investment.Spends {
		spend := &b.Investment.Spends[i]
		if spend.JobSearch {
			// The row starts the same search as the "Tìm việc" button, so it writes the same line.
			if b.JobSearch.StartText != "" && spend.Text != b.JobSearch.StartText || spend.Price != 0 || spend.Plan != nil || spend.MaxPerYear != 1 {
				bad(fmt.Errorf("spend %q: a job_search row is free, plans nothing, is taken once a year and its text is job_search.start_text", spend.ID))
			}
		}
		checkCard("spend", spend.ID, spend.Title, spend.Text, spend.Status, spend.Scene)
		checkEffects("spend", spend.ID, spend.Effects)
		if !nonnegativeFinite(spend.Price) || spend.MaxPerYear < 1 || !investmentRisk(spend.Dark, spend.Risk) {
			bad(fmt.Errorf("spend %q needs a nonnegative price, positive max_per_year and valid risk", spend.ID))
		}
		for _, other := range spend.Excludes {
			if !slices.ContainsFunc(b.Investment.Spends, func(s Spend) bool { return s.ID == other && s.ID != spend.ID }) {
				bad(fmt.Errorf("spend %q: excludes %q, which is not another spend", spend.ID, other))
			}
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
		if (spend.VisitHome || spend.MoveTo == MoveToOrigin) && !strings.Contains(spend.When, "abroad") {
			bad(fmt.Errorf("spend %q goes home: its when must read abroad (ADR 0032)", spend.ID))
		}
		for _, err := range b.checkFactHook(fmt.Sprintf("spend %q", spend.ID), spend.Facts) {
			bad(err)
		}
		if spend.MoveTo != "" && spend.MoveTo != MoveToOrigin && b.World.Territory(spend.MoveTo) == nil {
			bad(fmt.Errorf("spend %q: unknown destination Territory %q", spend.ID, spend.MoveTo))
		}
		if spend.Residence != "" && spend.Residence != "urban" && spend.Residence != "rural" {
			bad(fmt.Errorf("spend %q: residence must be urban or rural", spend.ID))
		}
		spend.when = investmentCondition("spend", spend.ID, spend.When, bad)
		for j := range spend.Locked {
			lock := &spend.Locked[j]
			if lock.When == "" || lock.Why == "" {
				bad(fmt.Errorf("spend %q: a locked entry needs when and why", spend.ID))
			}
			lock.when = investmentCondition("spend", spend.ID+" locked", lock.When, bad)
		}
		if (spend.VisitHome || spend.MoveTo == MoveToOrigin) && b.Homesick != nil {
			// A row that goes home is locked with the closure's reason while the way home is shut (ADR 0032).
			var shut []SpendLock
			for _, c := range b.Homesick.Closures {
				lock := SpendLock{When: fmt.Sprintf("home_closed == %q", c.ID), Why: c.Why}
				lock.when = investmentCondition("spend", spend.ID+" closure", lock.When, bad)
				shut = append(shut, lock)
			}
			spend.Locked = append(shut, spend.Locked...)
		}
		spend.confine = confinementOf(spend.When)
		if (spend.Group == "") != (spend.Variant == "") || spend.Group != "" && !ids["group:"+spend.Group] {
			bad(fmt.Errorf("spend %q needs a group of spend_groups together with a variant", spend.ID))
		}
		if spend.AutoEvery < 0 || spend.AutoEvery > 0 && (spend.Dark || spend.Plan != nil || spend.MoveTo != "" || spend.Habit != "" || spend.Price <= 0) {
			bad(fmt.Errorf("spend %q: auto_every needs a priced, bright spend that is no plan, move or Habit", spend.ID))
		}
	}
	b.checkLifestyle(bad, checkID, checkEffects)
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
		hint := [2]int{-1, -1} // the bright and dark spends that covered the year before: usually still open
		for year := b.World.From; year <= b.World.To; year++ {
			y := territory.At(year)
			env := Env{Age: 30, Year: year, Territory: territory.ID, Polity: territory.PolityAt(year).ID, GDP: y.GDP / 1000, Gini: y.Gini}
			if !b.Investment.hasSpendCoverage(env, &hint) {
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

// hasSpendCoverage reports whether some bright and some dark spend are open in env. hint holds the indices of the
// bright and dark spends that covered the previous check (-1: none); they are tried first and updated.
func (i Investment) hasSpendCoverage(env Env, hint *[2]int) bool {
	var found [2]bool // bright, dark
	for k, at := range hint {
		found[k] = at >= 0 && i.Spends[at].Available(env)
	}
	if found[0] && found[1] {
		return true
	}
	for at, spend := range i.Spends {
		k := 0
		if spend.Dark {
			k = 1
		}
		if !found[k] && spend.Available(env) {
			found[k], hint[k] = true, at
			if found[0] && found[1] {
				return true
			}
		}
	}
	return false
}

// checkSpendHooks validates what a spending option reads and schedules; it runs once the events are loaded.
// checkDebtHooks validates the outcome hooks of the debt card's default answers (content/life.yml debt.defaults).
func (b *Bundle) checkDebtHooks(add func(file string, err error)) {
	if b.Life.Debt == nil {
		return
	}
	for _, o := range b.Life.Debt.Defaults {
		at := fmt.Sprintf("debt default %q", o.ID)
		errs := append(b.checkFactHook(at, o.Facts), b.checkPlanHook(at, o.Plan)...)
		if o.Employment != "" && o.Employment != "dismiss" {
			errs = append(errs, fmt.Errorf("%s: employment must be dismiss or empty", at))
		}
		if err := b.checkKarmaHook(o.Karma, false); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", at, err))
		}
		for _, err := range errs {
			add("life.yml", err)
		}
	}
}

func (b *Bundle) checkSpendHooks(add func(file string, err error)) {
	for _, spend := range b.Investment.Spends {
		for _, err := range b.checkFactRefs(fmt.Sprintf("spend %q when", spend.ID), spend.When) {
			add("investment.yml", err)
		}
		for _, err := range b.checkPlanHook(fmt.Sprintf("spend %q", spend.ID), spend.Plan) {
			add("investment.yml", err)
		}
		if err := b.checkPlanWindow(spend); err != nil {
			add("investment.yml", err)
		}
	}
}
