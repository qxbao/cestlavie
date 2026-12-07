// Package engine simulates a Life. Pure Go, no I/O (ADR 0001).
//
// Deterministic: a Life's state is a function of (seed, birth year, content version, action
// log). The action log holds the choices made on decision cards and the Pursuit changes (see
// PursuitAction). Replay rebuilds exactly that state.
package engine

import (
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"

	"cestlavie/server/content"
	"cestlavie/server/internal/fmath"
)

// Status is the state of a Life.
type Status string

const (
	Running  Status = "running"
	Deciding Status = "deciding" // stopped at a decision card, waiting for Choose
	Dead     Status = "dead"
)

// Stats are the stats: 0–100, except Renown (−100–100, infamy is negative fame).
type Stats struct {
	Health     int `json:"health"`
	Happiness  int `json:"happiness"`
	Relations  int `json:"relations"`
	Knowledge  int `json:"knowledge"`
	Wealth     int `json:"wealth"` // era-adjusted: relative to the Territory–year's society
	Power      int `json:"power"`
	Renown     int `json:"renown"`
	Heat       int `json:"heat"` // cools down every year
	Underworld int `json:"underworld"`
	Devotion   int `json:"devotion"` // how deeply the Life holds its Faith
}

func (s *Stats) ptr(name string) *int {
	switch name {
	case content.StatHealth:
		return &s.Health
	case content.StatHappiness:
		return &s.Happiness
	case content.StatRelations:
		return &s.Relations
	case content.StatKnowledge:
		return &s.Knowledge
	case content.StatPower:
		return &s.Power
	case content.StatRenown:
		return &s.Renown
	case content.StatHeat:
		return &s.Heat
	case content.StatUnderworld:
		return &s.Underworld
	case content.StatDevotion:
		return &s.Devotion
	}
	return nil
}

// Effect is a change to one stat or Skill.
type Effect struct {
	Stat  string `json:"stat"`
	Delta int    `json:"delta"`
}

// Entry is one event line within a year.
type Entry struct {
	EventID              string              `json:"event_id"`
	Title                string              `json:"title,omitempty"`
	Text                 string              `json:"text"`
	Effects              []Effect            `json:"effects,omitempty"`
	MoneyChange          float64             `json:"money_change,omitempty"` // real Money gained or spent
	AfterlifeMoneyChange int64               `json:"afterlife_money_change,omitempty"`
	Conversion           *CurrencyConversion `json:"conversion,omitempty"`
	// Explanation is the one line saying why the roll went this way. It never carries numbers.
	Explanation string `json:"explanation,omitempty"`
	// Kind says which stream the line is from: "" or "event" (a card), "moment" or "system". Tone colours the
	// line (good | hard | plain, "" = plain) and Source names the data source of a statistic line.
	Kind   string `json:"kind,omitempty"`
	Tone   string `json:"tone,omitempty"`
	Source string `json:"source,omitempty"`
	// Pursuit is "main|secondary" when the card changed the Pursuit (the ledger shows it like a player's change).
	Pursuit string `json:"pursuit,omitempty"`
	// Heavy are the heavy tags of the card or Moment the line is from (content/safety.yml says what the client does
	// with them: help lines, and what a share leaves out).
	Heavy []string `json:"heavy,omitempty"`
	death string   // set by an outcome that ends the Life by choice (Life.Choose)
}

// Risk labels of a choice: qualitative, never a percentage.
const (
	RiskLow      = "low"
	RiskMedium   = "medium"
	RiskHigh     = "high"
	RiskReckless = "reckless"
)

// ChoiceOption is a displayed option of a decision card.
type ChoiceOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Risk  string `json:"risk"` // low | medium | high | reckless
	// Effects are the expected-change hints (see hints.go), strongest first.
	Effects []ChoiceEffect `json:"effects,omitempty"`
	// Detail is a line under the label (an engine card such as the business offer); Price, when set, is the real money
	// the option costs.
	Detail string  `json:"detail,omitempty"`
	Price  float64 `json:"price,omitempty"`
	// EndsSoul marks an option that closes the Soul (Abiding): auto mode never takes it.
	EndsSoul bool `json:"ends_soul,omitempty"`
	// Prospect is the person a dating, matchmaking or wedding option brings together with the Life (ADR 0023).
	Prospect *Figure `json:"prospect,omitempty"`
	// Offer is the job behind an option of the job board: rank, pay and the reason it is offered.
	Offer *JobOffer `json:"offer,omitempty"`
}

// Decision is the pending decision card.
type Decision struct {
	EventID string         `json:"event_id"`
	Title   string         `json:"title"`
	Text    string         `json:"text"`
	Choices []ChoiceOption `json:"choices"`
	// Previous is the choice id the player gave the last time this `remember` card came (empty = none): the
	// card shows it as the last answer and auto mode takes it.
	Previous string `json:"previous,omitempty"`
	// Heavy are the heavy tags of the card (the client shows help lines beside the ones content/safety.yml names).
	Heavy []string `json:"heavy,omitempty"`
	// Scene marks a quest step or a mortal-world crossing (empty for an event card or a stage scene);
	// Mortal says where and when a crossing happens.
	Scene   string      `json:"scene,omitempty"`
	Mortal  *MortalView `json:"mortal,omitempty"`
	Picture *Picture    `json:"scene_picture,omitempty"` // the scene drawn on the card
	// Figures are amounts to compare before choosing (the pay of the current job, an estimate), in real money.
	Figures []DecisionFigure `json:"figures,omitempty"`
	// Order is the display order of Choices (indexes into it; nil = declared order), read through Shown
	// (ADR 0035). Choices keep the declared order for the engine, the replay and the sims.
	Order []int `json:"-"`
}

// Year is the result of simulating one year.
type Year struct {
	Investments       *InvestmentView        `json:"investments,omitempty"`
	Residence         Residence              `json:"residence,omitzero"`
	CardTerritory     string                 `json:"-"` // Territory at the start of the year's card draw
	Year              int                    `json:"year"`
	Age               int                    `json:"age"`
	Entries           []Entry                `json:"entries,omitempty"`
	Decision          *Decision              `json:"decision,omitempty"`
	Died              bool                   `json:"died,omitempty"`
	DeathCause        string                 `json:"death_cause,omitempty"`
	Stats             Stats                  `json:"stats"` // after the year's effects (before the choice if there is a card)
	Money             Money                  `json:"money,omitzero"`
	AfterlifeMoney    int64                  `json:"afterlife_money,omitempty"`
	AfterlifeIncome   AfterlifeIncome        `json:"afterlife_income,omitzero"`
	AfterlifeSpending []AfterlifeSpendOption `json:"afterlife_spending,omitempty"`
	Skills            map[string]int         `json:"skills"`                  // same moment
	Figures           []Figure               `json:"figures,omitempty"`       // the roster, only in years where it changed
	Living            []Figure               `json:"living,omitempty"`        // Afterlife: the descendants and old enemies, only in years where they changed
	Open              []string               `json:"open_pursuits,omitempty"` // ids of the Pursuits available this year
	// In the Afterlife, Year and Age count the years in the Realm, Realm holds the Cosmology stats
	// (the shared memory stat included) and RealmID the Realm the year was spent in.
	Realm   map[string]int `json:"realm,omitempty"`
	RealmID string         `json:"realm_id,omitempty"`
	Picture *Picture       `json:"scene_picture,omitempty"` // the scene of the year (that of the card when there is one)
	Work    WorkView       `json:"work,omitzero"`
	// Facts are the Life facts, only in years where they changed (FactsChanged tells an empty list from an unchanged one).
	Facts        []FactView `json:"facts,omitempty"`
	FactsChanged bool       `json:"facts_changed,omitempty"`
	// Major marks a year with a big event (major.go); MajorKind names the first one. The client's
	// "next decision" run stops on it.
	Major     bool   `json:"major,omitempty"`
	MajorKind string `json:"major_kind,omitempty"`
}

// Life is a running Life.
type Life struct {
	endowment       map[string]int     // the birth offsets of Health and Knowledge (ageing.go, ADR 0036)
	wear            map[string]float64 // how far each ageing stat's ceiling has fallen from 100
	agedTold        map[string]bool    // the ageing stats whose first cut has been told
	cardBirth       bool               // a child was born on a card since the last year's childbirth draw
	imprintFx       imprintFx          // what the Imprints the Soul carries do through the Life (imprints.go)
	earned          []string           // Imprints the Life earned by its cards, for the next Life (ADR 0030)
	summits         map[string]bool    // the heights reached at least once (summit.go, ADR 0033)
	insuredYears    int                // years of social insurance paid in (pension.go, ADR 0034)
	peakWealth      int                // the highest Wealth since the age of 18 (`peak_wealth`)
	pensionTerr     *content.Territory // the Territory the Life retired in: its system pays the contributory pension
	insuredPay      float64            // the sum of those years' pay, in median incomes
	insuredYear     int                // the last year that paid in
	rec             *[]Year            // the Soul's trace of played years, when it keeps one
	c               *content.Bundle
	deathCause      string
	deathLine       string
	seed            uint64 // also mixed into the scene draw, so Lives born the same year see different skies
	rng             *rand.Rand
	birthYear       int
	origin          Origin
	identity        Identity
	terr            *content.Territory
	residenceKind   string
	parentWork      string            // the Occupation a Rebirth Gate option gives the father (Mods.ParentWork), until his first job
	disaster        *content.Disaster // the hard year where the Life lives (disaster.go), nil in a normal year
	disasterYear    int               // the year disaster was found for
	disasterHit     bool              // the hard year cut this Life's income
	karma           []KarmaDebt       // the open debts of the Soul's Karma Ledger (karma.go)
	lifeNo          int               // the number of this Life in its Soul (1 = the first)
	riteYears       map[string]int    // the years each rite has been kept (rites.go)
	homeVisit       int               // the last year the Life went home from away, 0 if never (homesick.go)
	homesickBand    int               // the homesickness band held now, index + 1 (0: none), shown with the facts
	homesickLine    int               // the year the band last wrote its line
	away            awayCache         // the year's homesickness values, reused by every env of the year (homesick.go)
	focusYears      map[string]int    // adult years by the Focus that shaped them (looking back at death)
	kindChosen      bool              // the player moved between town and country: job offers then lean to the new setting
	departures      []residenceDeparture
	faith           string  // the Faith the Life holds now (the birth Faith until a Conversion)
	branch          string  // the denomination within it (the birth one until a Conversion)
	atheist         bool    // deliberate atheism was confirmed: the Life ends in Dissolution
	memory          int     // past-life memory carried in (0 for a Soul that drank Meng Po's soup)
	familiar        int     // the player's other Souls (recorded input): a familiar stranger can only come from them
	familiarAge     int     // the one age at which a familiar stranger can come (-1 = none this Life)
	hazard          float64 // individual death-hazard modifier (Birth Standing, income fifth)
	year            int
	stats           Stats
	money           Money
	household       household
	moneyOpening    float64
	investment      investment
	market          moneyMarket
	economy         yearlyEconomy
	loan            loan
	pendingDebt     string
	pendingOffer    *bizOffer       // the business_offer card is on screen
	roundDue        string          // the Venture a Funding round waits for ("" for none): shown on the next year without another card
	roundDueYear    int             // the year it became due; it lapses after two years
	pendingRound    *roundOffer     // the business_round card is on screen
	boardOffered    map[string]bool // the routes the route board on screen shows (ADR 0016)
	skills          map[string]int
	main            string // main Pursuit id
	second          string // secondary Pursuit id, "" if none
	figures         []Figure
	figDirty        bool          // the roster changed since the last Year snapshot
	lastBetrayal    int           // the year an accomplice last turned (figures.betray_cooldown)
	weddingWorth    float64       // the net worth at the last wedding; a divorce shares what it grew by (ADR 0023)
	choosing        string        // the id of the choice being resolved, the key of its prospect (ADR 0023)
	remembered      []remembrance // lines about close Figures who died, due in a later year (kin.go)
	deeds           []Deed
	happySum        int // sum of yearly Happiness, for the Legacy
	lifeHappiness   []int32
	yearsSeen       int
	status          Status
	used            map[string]bool
	drawTerr        string            // the Territory drawEvents was built for
	drawEvents      []*content.Event  // the Life cards the random draw may take in drawTerr (see drawPool)
	drawPassages    []*content.Event  // the passage cards among drawEvents, in content order
	drawPressing    []*content.Event  // the pressing cards among drawEvents, in content order
	momentLast      map[string]int    // the Life year each Moment was last drawn (see moments.go)
	momentSig       map[string]string // the state signature when each Moment was last drawn (repetition control)
	seenBefore      map[string]bool   // card ids the Soul met in earlier Lives (drawn less often, see repetition.go)
	smallDrawn      int               // small cards drawn this Life (capped by the repetition settings)
	smallLast       int               // the year the last small card was drawn
	answers         map[string]string // the last answer to each `remember` card
	queue           []string
	pending         *content.Event
	started         bool      // whether the birth year (age 0) has been emitted
	endFired        bool      // the End of the Three Worlds already happened during this Life
	kalpa           int       // the Kalpa the Life is lived in
	worldLine       worldLine // the Soul's World Line in that Kalpa, with the Shifts made on it (worldline.go)
	cur             *Year
	work            employment
	office          officeState // the Office held (ADR 0017, office.go)
	resume          resumeRank  // the step a Life fell back to after losing a job above the lowest step (arc_hooks.go)
	applicationYear int
	jobSearchYear   int    // the year of the last job search; its result comes the year after (jobsearch.go)
	jobSearchFrom   string // the Occupation held when that search began ("" without one)
	credentials     map[string]bool
	credentialYear  int
	focus           string
	// resolvingFocus is set while a conditional Focus reads its environment, which then leaves `focus` empty:
	// the env's Focus is the active one, and finding it is what that condition decides.
	resolvingFocus bool
	facts          map[string]string // Life facts: a flag holds "true", a fact with values its value (ADR 0012)
	factEnvCache   map[string]any
	careCost       careCostCache  // the care_cost env map of one Territory and year (see latelife.go)
	factYear       map[string]int // the year each set fact last changed, for `fact_age` in the stat adaptation
	factsDirty     bool           // the facts changed since the last Year snapshot
	plans          []plan
	gentle         bool            // "Bớt cảnh nặng": heavy-tagged cards and Moments are never drawn (safety.go)
	finalYear      *Year           // the year of a death by choice, kept until the client asks for it (Soul.advance)
	illnessSince   int             // the year the active illness arc began
	chronicHidden  map[string]bool // chronic conditions the Life has but does not know yet
	homeEpoch      int             // the number of homes the Life has had before this one (see home.go)
	home           homeCache       // the home of the last year asked for
}

// Start begins a new Life. The zero Birth draws the year (uniformly over the World range) and
// the Territory (by the real births of that year); a set field overrides the draw. Birth
// Standing, Faith and income fifth are then drawn from the Territory–year.
func Start(c *content.Bundle, seed uint64, b Birth) (*Life, error) {
	return StartWith(c, seed, b, Mods{})
}

// Mods change what a Life starts with: the Imprints and the cost of the Rebirth Gate option it was
// reborn through. Both maps may be nil.
type Mods struct {
	Stats  map[string]int // stat deltas, clamped to the stat's range
	Skills map[string]int // Skill deltas, clamped to 0–100
	Money  float64        // years of median income
	// Memory is the past-life memory the Soul carries into the Life (0–100). Events read it as `memory`:
	// it is what makes a memory Anomaly possible.
	Memory int
	// Familiar is how many of the player's other Souls a familiar stranger can come from (recorded input).
	Familiar int
	// FamiliarAge is the age at which the familiar stranger comes (-1 = this Life has none).
	FamiliarAge int
	// Gentle skips every heavy-tagged card and Moment (the Soul's "Bớt cảnh nặng" setting, recorded input).
	Gentle bool
	// Kalpa and WorldSeed fix the World Line: the Soul's Kalpa and seed. Zero Kalpa = a Life on its own (Kalpa 1, its own seed).
	Kalpa     int
	WorldSeed uint64
	// Standing, Temperament and Gifts are the start a Rebirth Gate option sets (ADR 0022): the Birth Standing where the
	// Territory-year has it, the Temperament instead of the drawn one, Gifts added to the drawn ones.
	Standing    string
	Temperament string
	Gifts       []string
	// Residence ("rural" or "urban", "" to draw it) is the home a Rebirth Gate option names: "a village with an old
	// temple" is not born in a city (playtest 2026-12-01).
	Residence string
	// ParentWork is the Occupation a Rebirth Gate option names for the father ("a military family"), taken as his
	// first job when it is open to him; "" leaves it to the draw (2026-12-02 playtest).
	ParentWork string
	// Imprints are the ids of the Imprints the Soul carries into the Life: their lasting effects act through it
	// (ADR 0022) and cards read them as `imprint.<id>`.
	Imprints []string
	// Karma is the Soul's open Karma Ledger carried into the Life, and LifeNo the Life's number in its Soul
	// (0 = a Life on its own, the first).
	Karma  []KarmaDebt
	LifeNo int
	// Shifts are the World Line Shifts earlier Lives of the Soul made in this Kalpa (ADR 0031), oldest first.
	Shifts []WorldShift
	family BirthFamily
	seen   map[string]bool // card ids the Soul met in earlier Lives
}

// StartWith is Start with Mods applied to the starting stats and Skills.
func StartWith(c *content.Bundle, seed uint64, b Birth, m Mods) (*Life, error) {
	name, err := birthNameOverride(b.Name)
	if err != nil {
		return nil, err
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	o, t, hazard, err := draw(c, rng, b)
	if err != nil {
		return nil, err
	}
	o.inherit(t, m.family.Father)
	if income := m.family.IncomeFifth; income >= 1 && income <= fifths {
		o.IncomeFifth = income
	}
	setStanding := false
	if i := slices.Index(content.StandingIDs, m.Standing); i >= 0 && t.At(o.Year).Standing[i] > 0 && m.Standing != o.Standing {
		o.Standing, setStanding = m.Standing, true
	}
	if f := m.family.Father; f.Faith != "" || f.Standing != "" || m.family.IncomeFifth != 0 || setStanding {
		hazard = hazardModifier(c.Life.Modifiers, t.At(o.Year), o)
	}
	o.Sex = drawSex(newRand(mix(seed, 0, 10)), t.At(o.Year).MaleBirthShare)
	kind := residenceKind(seed, o.Year, t.At(o.Year).UrbanShare)
	if m.Residence == "rural" || m.Residence == "urban" {
		kind = m.Residence
	}
	l := &Life{
		c:             c,
		seed:          seed,
		rng:           rng,
		birthYear:     o.Year,
		origin:        o,
		terr:          t,
		residenceKind: kind,
		parentWork:    m.ParentWork,
		faith:         o.Faith,
		branch:        o.Branch,
		hazard:        hazard,
		year:          o.Year,
		skills:        map[string]int{},
		main:          c.DefaultPursuit().ID,
		status:        Running,
		used:          map[string]bool{},
		memory:        max(0, min(100, m.Memory)),
		seenBefore:    m.seen,
		familiar:      max(0, m.Familiar),
		familiarAge:   m.FamiliarAge,
		gentle:        m.Gentle,
		karma:         slices.Clone(m.Karma),
		lifeNo:        max(1, m.LifeNo),
	}
	kalpa, wseed := m.Kalpa, m.WorldSeed
	if kalpa == 0 {
		kalpa, wseed = 1, seed
	}
	l.kalpa, l.worldLine = kalpa, newWorldLine(c, DrawWorldLine(c, wseed, kalpa), m.Shifts)
	for _, s := range content.Stats {
		*l.stats.ptr(s) = c.Life.StartStats[s]
	}
	l.openMoneyYear()
	l.household.wealth = l.market.wealthAtRank((float64(o.IncomeFifth) - 0.5) / fifths)
	l.syncWealth()
	l.changeMoney(m.Money * l.market.medianIncome)
	for _, s := range content.Skills {
		l.skills[s] = c.Life.StartSkill
	}
	l.applyBirthTraits()
	l.carryImprints(m.Imprints)
	l.applyGateTraits(m.Temperament, m.Gifts)
	for _, s := range sortedKeys(m.Stats) {
		l.apply(s, m.Stats[s])
	}
	l.moneyOpening, l.money.LastYearChange = l.money.NetWorth, 0
	for _, s := range sortedKeys(m.Skills) {
		l.skills[s] = max(0, min(100, l.skills[s]+m.Skills[s]))
	}
	l.bornInto(m.family)
	l.drawEndowment(o.IncomeFifth)
	l.drawBirthFacts()
	if name != "" {
		l.identity.Name, l.identity.override = name, name
	}
	return l, nil
}

// Faith returns the Faith the Life holds now: the one it was born into, or the one it converted to.
func (l *Life) Faith() string { return l.faith }

// Branch returns the denomination within the Faith the Life holds now ("" if the Faith has none there).
func (l *Life) Branch() string { return l.branch }

// Atheist reports whether the Life confirmed deliberate atheism (the only way to Dissolution).
func (l *Life) Atheist() bool { return l.atheist }

// Origin returns where, when and into what the Life was born.
func (l *Life) Origin() Origin { return l.origin }

// Territory returns the Territory the Life was born in.
func (l *Life) Territory() *content.Territory { return l.c.World.Territory(l.origin.Territory) }

// Status returns the current status.
func (l *Life) Status() Status { return l.status }

// Stats returns the current stats.
func (l *Life) Stats() Stats { return l.stats }

// Skills returns a copy of the current Skills.
func (l *Life) Skills() map[string]int { return maps.Clone(l.skills) }

// Year returns the Life's current year.
func (l *Life) Year() int { return l.year }

// Age returns the current age.
func (l *Life) Age() int { return l.year - l.birthYear }

// LifeHappiness returns the Happiness at each yearly snapshot, starting at birth.
func (l *Life) LifeHappiness() []int32 { return slices.Clone(l.lifeHappiness) }

// Pending returns the pending decision card (nil if none).
func (l *Life) Pending() *Decision {
	if l.investment.decision != nil {
		return l.investment.decision
	}
	if l.status == Deciding && l.pending == nil {
		return l.cur.Decision
	}
	if l.pending == nil {
		return nil
	}
	// A spend may change Residence while this card is still awaiting an answer.
	return l.decisionOf(l.pending, l.cur.Decision.Picture)
}

// Advance simulates year after year until a decision card or death and returns the years
// run. Called while a decision is pending, it returns that same card without advancing.
func (l *Life) Advance() []Year {
	return l.advance(false)
}

func (l *Life) advance(quote bool) []Year {
	withQuotes := func(y Year) Year {
		if quote && !y.Died && l.status != Dead && l.hasInvestmentCatalogue() {
			view := l.Investments()
			y.Investments = &view
		}
		return y
	}
	if l.investment.decision != nil {
		y := Year{Year: l.money.Year, Age: l.money.Year - l.birthYear, Stats: l.stats, Skills: maps.Clone(l.skills),
			Money: l.money, Decision: l.investment.decision, Picture: l.investment.decision.Picture, Work: l.Work(), Residence: l.Residence()}
		return []Year{withQuotes(y)}
	}
	var out []Year
	switch l.status {
	case Dead:
		return nil
	case Deciding:
		return []Year{withQuotes(*l.cur)}
	}
	for l.status == Running {
		out = append(out, withQuotes(l.step()))
	}
	return out
}

// Choose applies a choice to the pending decision card and returns the outcome lines.
func (l *Life) Choose(choiceID string) ([]Entry, error) {
	if isInvestmentAction(choiceID) {
		return l.chooseInvestment(choiceID)
	}
	if l.investment.decision != nil {
		return nil, fmt.Errorf("the investment card is still pending")
	}
	if l.status != Deciding {
		return nil, fmt.Errorf("no pending decision card (status %s)", l.status)
	}
	if l.cur != nil && l.cur.Decision.EventID == content.JobOfferID {
		return l.chooseJobOffer(choiceID)
	}
	if l.pendingOffer != nil {
		return l.chooseBusinessOffer(choiceID)
	}
	if l.pendingRound != nil {
		return l.chooseRound(choiceID)
	}
	if l.pendingDebt != "" {
		e, err := l.chooseDebt(choiceID)
		if err != nil {
			return nil, err
		}
		l.finishChoice()
		return []Entry{e}, nil
	}
	var ch *content.Choice
	env := l.env()
	offers := l.boardOffered
	if l.pending.ID != content.RouteBoardID || offers == nil {
		offers = l.boardOffers(l.pending, env)
	}
	for i := range l.pending.Choices {
		if c := &l.pending.Choices[i]; c.ID == choiceID && c.Available(env) && l.offered(l.pending, c, offers) {
			ch = c
		}
	}
	if ch == nil {
		return nil, fmt.Errorf("choice %q does not belong to card %q", choiceID, l.pending.ID)
	}
	if l.pending.Remember {
		if l.answers == nil {
			l.answers = map[string]string{}
		}
		l.answers[l.pending.ID] = ch.ID
	}
	l.choosing = ch.ID
	var managed Entry
	l.hookBusiness(ch.Business, &managed)
	e := l.resolve(l.pending.ID, "", ch.Outcomes, true)
	e.Text += managed.Text
	l.choosing = ""
	if e.death != "" {
		return l.dieByChoice(e), nil
	}
	l.finishChoice()
	return []Entry{e}, nil
}

func (l *Life) finishChoice() {
	l.lifeHappiness[len(l.lifeHappiness)-1] = int32(l.stats.Happiness)
	l.pending, l.cur = nil, nil
	l.pendingDebt = ""
	l.boardOffered = nil
	l.status = Running
	l.year++
}

// Replay rebuilds a Life from seed + birth + action log, stopping right after the last action
// (before the next Advance). A choice is applied to the card the simulation stops at; a
// Pursuit change (PursuitAction) is applied at its year. Pass the resolved Origin year and
// Territory as the Birth to rebuild a stored Life.
func Replay(c *content.Bundle, seed uint64, b Birth, log []string) (*Life, error) {
	l, err := Start(c, seed, b)
	if err != nil {
		return nil, err
	}
	for i, id := range log {
		if isInvestmentAction(id) {
			if _, err := l.Choose(id); err != nil {
				return nil, fmt.Errorf("replay action #%d: %w", i, err)
			}
			continue
		}
		if year, focus, ok := parseFocusAction(id); ok {
			if err := l.setFocus(year, focus, false); err != nil {
				return nil, fmt.Errorf("replay action #%d: %w", i, err)
			}
			continue
		}
		if isWorkAction(id) {
			if _, err := l.ApplyWorkAction(id); err != nil {
				return nil, fmt.Errorf("replay action #%d: %w", i, err)
			}
			continue
		}
		if year, main, second, ok := parsePursuitAction(id); ok {
			if err := l.SetPursuit(year, main, second); err != nil {
				return nil, fmt.Errorf("replay action #%d: %w", i, err)
			}
			continue
		}
		l.Advance()
		if _, err := l.Choose(id); err != nil {
			return nil, fmt.Errorf("replay action #%d: %w", i, err)
		}
	}
	return l, nil
}

// step simulates exactly one year and hands it to the trace, if one is kept (see Soul.PlayedYears).
func (l *Life) step() Year {
	y := l.stepYear()
	if l.rec != nil {
		*l.rec = append(*l.rec, y)
	}
	return y
}

func (l *Life) stepYearRaw() Year {
	age := l.Age()
	y := Year{Year: l.year, Age: age, CardTerritory: l.terr.ID}
	l.openMoneyYear()
	l.refreshAway()
	if e, converted := l.conversionEntry(); converted {
		y.Entries = append(y.Entries, e)
	}

	if !l.started {
		l.started = true
		l.figDirty = true // the first year carries the starting roster
		y.Entries = append(y.Entries, Entry{EventID: "birth", Text: l.c.Life.BirthText})
	}
	if !l.endFired && l.year >= l.c.World.To { // a Life alive in the last timeline year meets the End
		l.endFired = true
		e := l.c.Afterlife.EndOfWorlds
		y.Entries = append(y.Entries, Entry{EventID: EndOfWorldsEvent, Title: e.Title, Text: e.LifeText})
		return l.recordDeath(y, EndOfWorldsEvent)
	}

	// Mortality: the Territory–year table at this age, scaled by the individual hazard modifier
	// (Birth Standing, income fifth) and by Health relative to its starting value.
	conditions := l.terr.At(l.year)
	scenarios := l.worldLine.activeAt(l.year, l.terr.ID)
	q := conditions.Mortality.Q(age)
	q = math.Min(1, q*mortalityMult(scenarios))
	if l.stats.Health <= 0 {
		q = 1
	} else {
		healthMod := 1 + float64(l.healthReference(age)-l.stats.Health)/100
		q = 1 - fmath.Pow(1-q, l.hazard*l.riskMult(age)*math.Max(healthMod, 0.2))
	}
	q = l.withArc(q)
	if l.rng.Float64() < q {
		if d := l.activeDisease(); d != nil { // death in an illness arc: the arc fixes the cause
			return l.recordDeath(y, d.Cause)
		}
		cause := l.drawDeathCause(conditions.CauseMix, scenarios)
		arc, started := l.beginArc(cause, age)
		if !started {
			return l.recordDeath(y, cause)
		}
		y.Entries = append(y.Entries, arc...) // a long illness plays this death out instead of a sudden one
	}
	if e, ok := l.disasterEntry(); ok && age > 0 {
		y.Entries = append(y.Entries, e)
	}
	if age == 0 { // a newborn has no events
		l.seal(&y)
		l.year++
		return y
	}
	l.lapseSchooling(age)
	y.Entries = append(y.Entries, l.advanceIllness(age)...)

	if e, gifted := l.leaveHome(); gifted {
		y.Entries = append(y.Entries, e)
	}
	l.adaptStats()
	y.Entries = append(y.Entries, l.ageStats(age)...)
	if age >= adultAge {
		l.peakWealth = max(l.peakWealth, l.stats.Wealth)
	}
	l.imprintYear()
	l.accrueInterest()
	y.Entries = append(y.Entries, l.advanceInvestments()...)
	if e, short := l.settleBudget(); short {
		y.Entries = append(y.Entries, e)
	}
	y.Entries = append(y.Entries, l.keepRites()...)
	y.Entries = append(y.Entries, l.missHome()...)
	y.Entries = append(y.Entries, l.advanceDistress()...)
	entries, childBorn := l.yearly()
	y.Entries = append(y.Entries, entries...)
	// A child born on a card (a choice, after the year was played) meets the risk of childbirth here, the next
	// year (ADR 0037: unplanned children now come by a card too, and only the silent birth was drawn before).
	childBorn, l.cardBirth = childBorn || l.cardBirth, false
	if childBorn && l.origin.Sex == "female" && l.workRand(l.year, maternalStream).Float64() < conditions.MaternalMortality {
		return l.recordDeath(y, "maternal")
	}
	l.advanceFocus()
	y.Entries = append(y.Entries, l.advanceWork()...)
	y.Entries = append(y.Entries, l.advanceOffice()...)
	y.Entries = append(y.Entries, l.resolveJobSearch()...)
	y.Open = l.openPursuits()
	y.Entries = append(y.Entries, l.systemLines(age)...)

	// The year's card is decided before its Moments are drawn, so a year that ends on a decision counts as busy
	// (repetition control, life.yml `repetition.busy`).
	var debtStop, jobStop *Decision
	// A defining event of the year takes it before a debt or a job offer, which come back the year after: a major
	// card often holds for one year only (the June 1987 marches), and a debt card would lose it for good.
	majorDue := l.majorDue()
	// A queued follow-up and a plan already a year late come before the debt card too: it returns every year while the
	// debt lasts, and behind it a "next year" card waited years (2026-12-03 playtest).
	if l.money.Debt > 0 && !majorDue && len(l.queue) == 0 && !l.planOverdue() {
		debtStop = l.debtCard()
	}
	var ev *content.Event
	if majorDue {
		ev = l.pickEvent()
	} else if debtStop == nil && (l.passageDue() || len(l.queue) > 0 || l.planOverdue() || !l.work.searching && l.planDue()) {
		// A rite of passage takes its year before a job offer too (2026-12-01 playtest: a job offer, a typhoon and a
		// planned card pushed a university entrance exam from 18 to 24), and so does a card the Life planned, unless
		// the Life went looking for work itself (2026-12-01 playtest: "next year" business offers came two and three
		// years late behind unsolicited job offers).
		ev = l.pickEvent()
	} else if debtStop == nil {
		var missed []Entry
		if jobStop, missed = l.jobOfferCard(); jobStop == nil {
			y.Entries = append(y.Entries, missed...)
			ev = l.pickEvent()
		}
	}
	busy := len(y.Entries)
	if debtStop != nil || jobStop != nil || ev != nil {
		busy++
	}
	y.Entries = append(y.Entries, l.drawMoments(age, busy)...)

	if debtStop != nil {
		if card := l.debtCard(); card != nil { // rebuilt: a Moment may have moved the savings its repay choice reads
			return l.stopForDebt(y, card)
		}
		l.seal(&y)
		l.year++
		return y
	}
	if jobStop != nil {
		return l.stopForCard(y, jobStop)
	}
	if ev != nil {
		l.used[ev.ID] = true
		if ev.ID == content.BusinessOfferID {
			return l.stopForCard(y, l.businessOfferCard(ev))
		}
		if len(ev.Choices) > 0 {
			l.pending = ev
			return l.stopForCard(y, l.decisionOf(ev, l.picture(ev.Scene)))
		}
		y.Entries = append(y.Entries, l.resolve(ev.ID, ev.Title, ev.Outcomes, false))
	} else if l.money.Debt == 0 {
		if card := l.debtCard(); card != nil {
			return l.stopForDebt(y, card)
		}
	}
	if card := l.roundCard(); card != nil { // a year without another card may end on a Funding round
		return l.stopForCard(y, card)
	}
	l.seal(&y)
	l.year++
	return y
}

func (l *Life) stopForDebt(y Year, card *Decision) Year {
	l.pendingDebt = card.EventID
	card.Picture = l.picture(l.c.Event(card.EventID).Scene)
	return l.stopForCard(y, card)
}

func (l *Life) stopForCard(y Year, card *Decision) Year {
	l.status = Deciding
	y.Decision = card
	l.seal(&y)
	l.cur = &y
	return y
}

// seal records the end-of-year snapshot in y.
func (l *Life) seal(y *Year) {
	y.Residence = l.Residence()
	if y.Decision != nil {
		y.Picture = y.Decision.Picture
	} else {
		y.Picture = l.picture(nil)
	}
	y.Stats = l.stats
	y.Money = l.money
	y.Work = l.Work()
	y.Skills = maps.Clone(l.skills)
	if l.figDirty {
		y.Figures = l.Figures()
		l.figDirty = false
	}
	if l.factsDirty {
		y.Facts, y.FactsChanged = l.Facts(), true
		l.factsDirty = false
	}
	l.happySum += l.stats.Happiness
	l.lifeHappiness = append(l.lifeHappiness, int32(y.Stats.Happiness))
	l.yearsSeen++
}

// env is the environment condition expressions are evaluated in, for the current state.
func (l *Life) env() content.Env {
	return l.envAt(l.year)
}

func (l *Life) envAt(year int) content.Env {
	e := l.economy
	wealth := l.stats.Wealth
	if l.money.Year != year {
		e = economyAt(l.terr, year, l.worldLine)
		wealth = l.wealthRankAt(e.market(), year-l.birthYear)
	}
	alive := make(map[string]int, len(content.Roles))
	for _, r := range content.Roles {
		alive[r] = 0
	}
	for _, f := range l.figures {
		if f.Alive {
			alive[f.Role]++
		}
	}
	env := content.Env{
		Imprint: l.imprintFx.held,
		Assets:  l.investment.ownedAssets, Businesses: l.investment.ownedBusinesses, BizScale: l.bizScale(), BrightBusinesses: l.brightBusinesses(), BizValue: l.bizValue(),
		Age: year - l.birthYear, Year: year,
		Health: l.stats.Health, Happiness: l.stats.Happiness,
		Relations: l.stats.Relations, Knowledge: l.stats.Knowledge,
		Wealth: wealth, Power: l.stats.Power, Renown: l.stats.Renown,
		Heat: l.stats.Heat, Underworld: l.stats.Underworld, Devotion: l.stats.Devotion, Faith: l.faith, Branch: l.branch,
		Skills: l.skills, Alive: alive, Facts: l.factEnv(),
		Origin: l.origin.Territory, Residence: l.residenceKind, YearsHere: l.yearsHere(year), Bond: l.bond(), Kin: l.kinEnv(),
		Standing: l.origin.Standing, Territory: l.terr.ID, Polity: l.terr.PolityAt(year).ID,
		Sex:           l.origin.Sex,
		AssistedDying: l.assistedLegal(),
		Pursuit:       l.main, Secondary: l.second, Memory: l.memory, Familiar: l.familiarIf(),
		GDP: e.gdp / 1000, Gini: e.gini, Kalpa: l.kalpa, Unrest: e.unrest,
	}
	home := l.homeFor(year)
	env.HomeHas, env.Bank, env.StockMarket, env.StateHousing = home.has, home.bank, home.stock, home.housing
	l.setWorkEnv(&env)
	l.setHomeEnv(&env)
	l.setLateEnv(&env)
	l.setContextEnv(&env, year)
	l.setAwayEnv(&env) // last: its terms and closures read the whole env
	return env
}

// pickEvent takes a queued follow-up first, then draws at random by weight.
func (l *Life) pickEvent() *content.Event {
	jobID := ""
	if l.work.job != nil {
		jobID = l.work.job.ID
	}
	// A plan that a defining event, a passage or a debt already pushed back a year comes first, even before a queued
	// follow-up: its card says "next year", and it waited three to five (2026-12-02 and 12-03 playtests: a party
	// application, a visit home, a language course).
	if e := l.duePlan(jobID, true); e != nil {
		return e
	}
	if len(l.queue) > 0 {
		id := l.queue[0]
		l.queue = l.queue[1:]
		// A follow-up keeps the confinement rule of the draw (ADR 0015): a card not written for the cell or the
		// barracks does not reach a Life held there.
		if e := l.c.Event(id); e != nil && !l.skipHeavy(e.Heavy) && e.InBucket(l.terr.ID, l.year) && e.ForOrigin(l.origin.Territory) && e.InOccupation(jobID, l.work.rank) &&
			e.DrawableIn(l.confinement()) && e.StillHolds(l.env()) && l.plannedHolds(e) {
			return e
		}
	}
	var env any = l.env() // boxed once for the whole scan
	place := l.confinement()
	// A defining event of the year comes before any ordinary card and does not wait for the event-chance roll. It
	// reaches a confined Life only when its `when` names the confinement, as every card does (ADR 0015, amended
	// 2026-12-02: most major cards did not guard themselves and offered civilian choices in a cell).
	if e := l.pickMajor(env, jobID, place); e != nil {
		return e
	}
	// A rite of passage (a school entrance, an exam) comes in the first year its window opens, without the roll either.
	// Both come before a planned card, which waits for the next year: a major card holds for its year only and a
	// passage has a narrow window (2026-12-01 playtest), while a plan stays due until it is drawn.
	if e := l.pickPassage(env, jobID, place); e != nil {
		return e
	}
	if e := l.duePlan(jobID, false); e != nil {
		return e
	}
	if l.rng.Float64() >= l.c.Life.EventChance {
		return nil
	}
	// A pressing card whose `when` holds takes the year's card before the ordinary ones (the law at the door of a Life
	// whose Hiềm nghi stays high); several share the year by weight.
	pool := l.drawPool()
	if e := l.pickWeighted(l.drawPressing, env, jobID, place); e != nil {
		return e
	}
	var cands []*content.Event
	var total float64
	for _, e := range pool {
		if !l.drawable(e, env, jobID, place) {
			continue
		}
		if e.Small && !l.smallAllowed() {
			continue
		}
		cands = append(cands, e)
		total += l.drawWeight(e)
	}
	if len(cands) == 0 {
		return nil
	}
	r := l.rng.Float64() * total
	pick := cands[len(cands)-1]
	for _, e := range cands {
		w := l.drawWeight(e)
		if r < w {
			pick = e
			break
		}
		r -= w
	}
	if pick.Small {
		l.smallDrawn, l.smallLast = l.smallDrawn+1, l.year
	}
	return pick
}

// drawPool lists, in content order, the cards the random draw could ever take in the Life's current Territory: no
// planned, debt, job-offer or Afterlife card and no history card of another Territory. drawable still checks
// them all; the pool only spares each year a scan over thousands of cards that can never qualify.
func (l *Life) drawPool() []*content.Event {
	if l.drawEvents == nil || l.drawTerr != l.terr.ID {
		l.drawTerr, l.drawEvents, l.drawPassages, l.drawPressing = l.terr.ID, make([]*content.Event, 0, len(l.c.Events)), nil, nil
		for _, e := range l.c.Events {
			if !e.DebtDecision && !e.Planned && len(e.Realms) == 0 && e.ID != content.JobOfferID && e.InTerritory(l.terr.ID) {
				l.drawEvents = append(l.drawEvents, e)
				switch e.Salience {
				case content.SaliencePassage:
					l.drawPassages = append(l.drawPassages, e)
				case content.SaliencePressing:
					l.drawPressing = append(l.drawPressing, e)
				}
			}
		}
	}
	return l.drawEvents
}

// pickWeighted draws by weight among the cards of list the random draw may take now (nil when none may).
func (l *Life) pickWeighted(list []*content.Event, env any, jobID, place string) *content.Event {
	var cands []*content.Event
	var total float64
	for _, e := range list {
		if l.drawable(e, env, jobID, place) {
			cands = append(cands, e)
			total += l.drawWeight(e)
		}
	}
	if len(cands) == 0 {
		return nil
	}
	r := l.rng.Float64() * total
	for _, e := range cands {
		if w := l.drawWeight(e); r < w {
			return e
		} else {
			r -= w
		}
	}
	return cands[len(cands)-1]
}

// drawable reports whether the random draw may take e now: a Life card of this bucket, occupation, scenario and
// Pursuit that is not used up and whose `when` holds.
func (l *Life) drawable(e *content.Event, env any, jobID, place string) bool {
	// The cheap field checks come first (most cards belong to another bucket), the map lookups after them.
	if e.DebtDecision || e.Planned || len(e.Realms) > 0 || !e.InBucket(l.terr.ID, l.year) || !e.ForOrigin(l.origin.Territory) || !e.DrawableIn(place) || l.skipHeavy(e.Heavy) {
		return false
	}
	if e.ID == content.JobOfferID || (e.Once && l.used[e.ID]) || !e.InOccupation(jobID, l.work.rank) || !l.eligibleScenario(e) {
		return false
	}
	if len(e.Pursuits) > 0 && !slices.Contains(e.Pursuits, l.main) && !slices.Contains(e.Pursuits, l.second) {
		return false
	}
	ok, err := e.Eligible(env)
	return err == nil && ok
}

// majorDue reports whether a defining event can be drawn this year, without drawing from the RNG.
func (l *Life) majorDue() bool {
	jobID := ""
	if l.work.job != nil {
		jobID = l.work.job.ID
	}
	var env any = l.env()
	for _, e := range l.c.Majors() {
		if l.drawable(e, env, jobID, l.confinement()) {
			return true
		}
	}
	return false
}

// passageDue reports whether a passage card can be drawn this year, without drawing from the RNG.
func (l *Life) passageDue() bool {
	jobID := ""
	if l.work.job != nil {
		jobID = l.work.job.ID
	}
	return l.pickPassage(l.env(), jobID, l.confinement()) != nil
}

// pickMajor draws among the eligible major cards (Salience "major") by weight, nil when none is eligible this year.
func (l *Life) pickMajor(env any, jobID, place string) *content.Event {
	var cands []*content.Event
	var total float64
	for _, e := range l.c.Majors() {
		if l.drawable(e, env, jobID, place) {
			cands = append(cands, e)
			total += e.Weight
		}
	}
	if len(cands) == 0 {
		return nil
	}
	r := l.rng.Float64() * total
	for _, e := range cands {
		if r < e.Weight {
			return e
		}
		r -= e.Weight
	}
	return cands[len(cands)-1]
}

// pickPassage takes the eligible passage card (Salience "passage") of the highest weight, the first in content order
// on a tie, nil when none is. It draws nothing from the RNG: passages are certain, so their windows, conditions and
// weights alone decide when they come (a school exam of weight 10000 comes before an age milestone of weight 1000).
func (l *Life) pickPassage(env any, jobID, place string) *content.Event {
	l.drawPool()
	var pick *content.Event
	for _, e := range l.drawPassages {
		if (pick == nil || e.Weight > pick.Weight) && l.drawable(e, env, jobID, place) {
			pick = e
		}
	}
	return pick
}

// resolve draws an outcome by its odds-adjusted weight and applies its consequences. Choice
// outcomes carry an explanation when luck or an odds modifier decided them; automatic ones only for a modifier.
func (l *Life) resolve(eventID, title string, outs []content.Outcome, fromChoice bool) Entry {
	env := l.env()
	weights := make([]float64, len(outs))
	hits := make([][]*content.Odds, len(outs))
	var total float64
	for i := range outs {
		weights[i], hits[i] = outs[i].Adjusted(env)
		total += weights[i]
	}
	r := l.rng.Float64() * total
	pickIdx := len(outs) - 1
	for i, w := range weights {
		if r < w {
			pickIdx = i
			break
		}
		r -= w
	}
	pick := outs[pickIdx]
	e := Entry{EventID: eventID, Title: title, Text: pick.Text, Heavy: l.c.HeavyOf(eventID), death: pick.Death}
	l.changeEmployment(pick.Employment, &e)
	// The Credential first: a `join` into the Occupation that asks for it (a commission on graduating) needs it held.
	if credential := l.c.Credential(pick.Credential); credential != nil && credential.Recognised(env) {
		l.grantCredential(pick.Credential, false)
	}
	l.hookJoin(pick.Join, &e)
	if len(hits[pickIdx]) > 0 || fromChoice && rolled(weights) {
		e.Explanation = l.explain(hits[pickIdx])
	}

	effects := pick.EffectsFor(l.faith)
	for _, s := range sortedKeys(effects.Stats) {
		l.apply(s, effects.Stats[s])
		e.Effects = append(e.Effects, Effect{Stat: s, Delta: effects.Stats[s]})
	}
	if pick.Effects.Money != 0 {
		e.MoneyChange = pick.Effects.Money * l.market.medianIncome
		l.changeMoney(e.MoneyChange)
	}
	if len(pick.AssetLoss)+len(pick.BusinessLoss) != 0 {
		e.MoneyChange -= l.loseHoldings(pick.AssetLoss, pick.BusinessLoss)
	}
	for _, s := range sortedKeys(pick.Skills) {
		l.skills[s] = max(0, min(100, l.skills[s]+pick.Skills[s]))
		e.Effects = append(e.Effects, Effect{Stat: s, Delta: pick.Skills[s]})
	}
	for _, d := range pick.Deeds {
		l.deeds = append(l.deeds, Deed{Year: l.year, Age: l.Age(), Kind: d, EventID: eventID})
	}
	for _, f := range pick.Figures {
		l.addFigure(f.Role, f.Attachment, f.Loyalty)
	}
	if pick.Faith != "" {
		if pick.Faith != l.faith {
			e.Text += l.faithLine(pick.Faith)
		}
		l.faith = pick.Faith
		l.branch = pick.Branch
		if l.branch == "" {
			l.branch = l.terr.MainBranch(pick.Faith)
		}
		l.atheist = false // a Conversion after a confirmed atheism ends the atheism
	}
	if pick.Atheism {
		l.atheist = true
	}
	if pick.Then != "" {
		l.queue = append(l.queue, pick.Then)
	}
	enrolled := l.facts[factEnrolled] != ""
	l.setFacts(pick.Facts)
	if !enrolled && l.facts[factEnrolled] != "" {
		l.leaveJobForSchool(eventID, &e)
	}
	if pick.Plan != nil {
		l.schedule(pick.Plan, l.year, eventID)
	}
	l.hookPartner(pick.Partner, eventID, &e)
	l.hookKin(pick.Kin)
	l.hookRetire(pick.Retire, &e)
	l.hookOffice(pick.Office, &e)
	l.hookBusiness(pick.Business, &e)
	e.Title, e.Text = l.fillFamilyNames(e.Title), l.fillFamilyNames(e.Text) // titles too: "{Parents} không đồng ý" (2026-12-02 replay)
	l.hookPursuit(pick.Pursuit, &e)
	l.moveTo(pick.MoveTo, l.year, &e)
	l.moveWithin(pick.Residence, &e)
	l.visitHome(pick.VisitHome, l.year)
	l.hookKarma(pick.Karma)
	l.earnImprint(pick.Imprint)
	l.hookWorld(pick.World, eventID, &e)
	return e
}

// rolled reports whether more than one outcome could have come: a choice with a single possible outcome was not left
// to luck, so it carries no "luck" line.
func rolled(weights []float64) bool {
	possible := 0
	for _, w := range weights {
		if w > 0 {
			possible++
		}
	}
	return possible > 1
}

// explain is the one-line reason of a roll: the (at most two) modifiers that moved the picked
// outcome most, or luck when none applied.
func (l *Life) explain(hits []*content.Odds) string { return explainHits(l.c, hits) }

func explainHits(c *content.Bundle, hits []*content.Odds) string {
	ex := c.Life.Explain
	// Only what made the outcome likelier explains it: a factor that cut its chance is no cause of it (2026-12-01
	// playtest: a drop-out read "Vì nhà đủ ăn, không cần bạn bỏ học đỡ đần").
	hits = slices.DeleteFunc(slices.Clone(hits), func(h *content.Odds) bool { return h.Mult < 1 })
	if len(hits) == 0 {
		return ex.Luck
	}
	sorted := slices.Clone(hits)
	sort.SliceStable(sorted, func(i, j int) bool {
		return math.Abs(fmath.Log(sorted[i].Mult)) > math.Abs(fmath.Log(sorted[j].Mult))
	})
	var whys []string
	for _, h := range sorted[:min(2, len(sorted))] {
		whys = append(whys, h.Why)
	}
	return ex.Prefix + " " + strings.Join(whys, ex.Sep) + "."
}

// riskOf is the qualitative risk of a choice: the odds-adjusted share of its Bad outcomes.
func (l *Life) riskOf(outs []content.Outcome) string { return riskIn(l.env(), outs) }

func riskIn(env content.Env, outs []content.Outcome) string {
	var total, bad float64
	for i := range outs {
		w, _ := outs[i].Adjusted(env)
		total += w
		if outs[i].Bad {
			bad += w
		}
	}
	return failRisk(bad / total)
}

// failRisk is the qualitative label of a share p of failing outcomes.
func failRisk(p float64) string {
	switch {
	case p < 0.2:
		return RiskLow
	case p < 0.4:
		return RiskMedium
	case p < 0.65:
		return RiskHigh
	default:
		return RiskReckless
	}
}

func (l *Life) decisionOf(e *content.Event, picture *Picture) *Decision {
	d := &Decision{EventID: e.ID, Title: l.fillFamilyNames(e.Title), Text: l.fillFamilyNames(e.Text), Picture: picture, Heavy: e.Heavy}
	env := l.env()
	offers := l.boardOffers(e, env)
	if e.ID == content.RouteBoardID {
		l.boardOffered = offers // a choice is checked against what was shown, even if a spend changes the state meanwhile
	}
	for i := range e.Choices {
		c := &e.Choices[i]
		if c.Available(env) && l.offered(e, c, offers) {
			d.Choices = append(d.Choices, ChoiceOption{ID: c.ID, Label: l.fillFamilyNames(c.Label), Risk: riskIn(env, c.Outcomes), Effects: outcomeHints(env, c.Outcomes),
				Detail: c.Detail, Prospect: l.prospectOf(e.ID, c)})
			if e.Remember && l.answers[e.ID] == c.ID {
				d.Previous = c.ID
			}
		}
	}
	if e.ID != content.RouteBoardID { // the route board lists ways abroad in its own order
		d.Order = displayOrder(l.seed, l.year, e.ID, len(d.Choices))
	}
	return d
}

func (l *Life) apply(stat string, d int) {
	if stat == content.StatWealth {
		l.changeMoney(float64(d) * l.market.medianIncome / 10)
		return
	}
	if stat == content.StatHeat && d > 0 {
		d = l.boosted(&l.imprintFx.heatCarry, d, l.imprintFx.heat)
	}
	if p := l.stats.ptr(stat); p != nil {
		v := clampStat(stat, *p+d)
		if d > 0 { // a gain stops at the ageing ceiling (ADR 0036); a stat already above it is not pushed down here
			v = min(v, max(*p, l.ceiling(stat)))
		}
		*p = v
	}
}

func clampStat(stat string, v int) int {
	lo, hi := content.StatRange(stat)
	return max(lo, min(hi, v))
}

func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// familiarIf is the familiar-Soul count the cards see: only in the one year the stranger comes.
func (l *Life) familiarIf() int {
	if l.Age() == l.familiarAge {
		return l.familiar
	}
	return 0
}
