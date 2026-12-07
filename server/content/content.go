// Package content loads and validates the game's declarative content (YAML + expr-lang).
//
// Load is the single gate shared by the server and the linter, so invalid content never
// reaches the engine. All problems are collected (errors.Join) with their file names.
package content

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/expr-lang/expr/vm"
	"gopkg.in/yaml.v3"
)

// Stats. The names are used in YAML and in condition expressions. All are 0–100 except Renown
// (−100–100: infamy is negative fame).
const (
	StatHealth     = "health"
	StatHappiness  = "happiness"
	StatRelations  = "relations"
	StatKnowledge  = "knowledge"
	StatWealth     = "wealth" // era-adjusted: a position relative to the Territory–year's society
	StatPower      = "power"
	StatRenown     = "renown"
	StatHeat       = "heat" // cools down over time
	StatUnderworld = "underworld"
	StatDevotion   = "devotion" // how deeply the Life holds its Faith, 0–100
)

// Stats lists the writable Life stats in a fixed order. Wealth is derived from Money.
var Stats = []string{
	StatHealth, StatHappiness, StatRelations, StatKnowledge,
	StatPower, StatRenown, StatHeat, StatUnderworld, StatDevotion,
}

// StatRange is the inclusive range of a stat.
func StatRange(s string) (lo, hi int) {
	if s == StatRenown {
		return -100, 100
	}
	return 0, 100
}

// Env is the environment condition expressions are evaluated in.
type Env struct {
	Assets     map[string]bool `expr:"assets"`
	Businesses map[string]bool `expr:"businesses"`
	// BizScale is the Scale of the largest business the Life holds (0 without one): 12 a leading firm, 40 a group,
	// 200 a multinational (investment.yml business_rules.stages).
	BizScale float64 `expr:"biz_scale"`
	// BrightBusinesses counts the businesses held that are not dark: a card about customers and staff does not fit a
	// protection racket (2026-12-02 playtest).
	BrightBusinesses int `expr:"bright_businesses"`
	// BizValue is the value of the Life's most valuable business in years of its market's median income (0 without
	// one): a card that pays out of a sale of shares reads it, since a high Scale can sit on a firm worth little
	// (2026-12-01 playtest: a Scale-22 firm worth 59,000 was offered a listing that paid three times that).
	BizValue        float64         `expr:"biz_value"`
	Age             int             `expr:"age"`
	Year            int             `expr:"year"`
	Health          int             `expr:"health"`
	Happiness       int             `expr:"happiness"`
	Relations       int             `expr:"relations"`
	Knowledge       int             `expr:"knowledge"`
	Wealth          int             `expr:"wealth"`
	Power           int             `expr:"power"`
	Renown          int             `expr:"renown"`
	Heat            int             `expr:"heat"`
	Underworld      int             `expr:"underworld"`
	Devotion        int             `expr:"devotion"`
	Skills          map[string]int  `expr:"skills"` // by Skill id
	Alive           map[string]int  `expr:"alive"`  // living Figures by role
	Standing        string          `expr:"standing"`
	Sex             string          `expr:"sex"`
	Territory       string          `expr:"territory"`
	Polity          string          `expr:"polity"`
	Pursuit         string          `expr:"pursuit"`
	Secondary       string          `expr:"secondary"`
	GDP             float64         `expr:"gdp"`  // Territory–year GDP per capita (thousand international dollars)
	Gini            float64         `expr:"gini"` // Territory–year income inequality, 0–1
	Faith           string          `expr:"faith"`
	Branch          string          `expr:"branch"`     // the denomination within the Faith ("" if it has none)
	Memory          int             `expr:"memory"`     // past-life memory carried into the Life (an Anomaly needs some)
	Familiar        int             `expr:"familiar"`   // the player's other Souls a familiar stranger can come from (an Anomaly needs one)
	Realm           string          `expr:"realm"`      // the Realm of the Afterlife ("" in a Life)
	Soul            map[string]int  `expr:"soul"`       // Cosmology stats by id, in the Afterlife
	Quests          int             `expr:"quests"`     // in the Afterlife: the quest lines finished so far
	Remembered      bool            `expr:"remembered"` // in the Afterlife: a living spouse or descendant still keeps the altar
	Role            string          `expr:"role"`       // the Afterlife Role held ("" if none)
	Rank            string          `expr:"rank"`       // the rank id in that Role
	Imprint         map[string]bool `expr:"imprint"`    // the Imprints the Soul holds (imprint.<id>)
	Peak            int             `expr:"peak"`       // the highest rank number (1 = bottom) reached this Afterlife, 0 without a Role
	Kalpa           int             `expr:"kalpa"`      // the Soul's Kalpa (1 = the first; an Anomaly of a former Kalpa needs more)
	Unrest          float64         `expr:"unrest"`     // unrest the World Line adds to the Territory–year (0 without a scenario)
	Occupation      string          `expr:"occupation"`
	OccupationYears int             `expr:"occupation_years"`
	OccupationKind  string          `expr:"occupation_kind"` // the Occupation's kind: "bright", "grey" or "dark" ("" without one)
	Credentials     map[string]bool `expr:"credentials"`     // held Credentials, true where recognised in the Territory and year
	Held            map[string]bool `expr:"held"`            // held Credentials, recognised or not (a licence to re-earn abroad)
	// Facts holds every declared Life fact: a flag as a bool, a fact with values as its value ("" when unset).
	Facts map[string]any `expr:"facts"`
	// Origin is the Territory of birth; Residence is "urban" or "rural"; YearsHere counts the years since the Life
	// arrived in its current Territory (its age if it never moved).
	Origin    string `expr:"origin"`
	Residence string `expr:"residence"`
	YearsHere int    `expr:"years_here"`
	// Focus, Temperament and FactAge: the Focus in force, the Temperament, and the years since each set fact was set
	// (`fact_age.married` is how long the Life has been married). Every condition reads them.
	Focus       string         `expr:"focus"`
	Temperament string         `expr:"temperament"`
	FactAge     map[string]int `expr:"fact_age"`
	// Recession, StateJobs and WorkYears (every condition reads them, the job-search odds among them): a fall of
	// GDP per person or heavy unrest this year, a year in which private trade is banned in the Territory
	// (`business_bans`, so the state assigns the jobs), and the years the Life has held any Occupation.
	Recession bool `expr:"recession"`
	StateJobs bool `expr:"state_jobs"`
	WorkYears int  `expr:"work_years"`
	// Disaster is the kind of hard year where the Life lives ("" in a normal year: flood, typhoon, drought, famine,
	// earthquake…), DisasterEvent the id of a sourced disaster ("" for a bad season) and DisasterHit whether it cut
	// this Life's income (disasters.yml, ADR 0027). Every condition reads them.
	Disaster string `expr:"disaster"`
	// Karma holds the open debts of the Karma Ledger made in earlier Lives, by kind (ADR 0028): `karma.betrayed_friend`.
	Karma map[string]bool `expr:"karma"`
	// WorldNow and WorldAhead read the Soul's World Line, Shifts included, in the Life's Territory (ADR 0031), one key
	// per scenario: `world_now.regional_war` while it bends the Territory this year, `world_ahead.regional_war` when
	// it will in a later year of its window.
	WorldNow      map[string]bool `expr:"world_now"`
	WorldAhead    map[string]bool `expr:"world_ahead"`
	DisasterEvent string          `expr:"disaster_event"`
	DisasterHit   bool            `expr:"disaster_hit"`
	// Bond is the attachment (0–100) of the living partner or spouse, 0 without one (the love and family arc).
	Bond int `expr:"bond"`
	// Kin is who the Life is close to or estranged from, by Figure role (friends and kin, ADR 0013).
	Kin KinEnv `expr:"kin"`
	// Office is the Office the Life holds (ADR 0017): office.id, office.track, office.rank (1-based, 0 without one),
	// office.top, office.way and office.years.
	Office OfficeEnv `expr:"office"`
	// Summit holds the heights the Life has reached at least once (ADR 0033): `summit.politics` and `summit.army` (the
	// top rung of that Office track), `summit.coup` (an Office seized by a Coup), `summit.billion` (a Venture valued at
	// a billion constant dollars) and `summit.<occupation>` (its top rank).
	Summit map[string]bool `expr:"summit"`
	// InsuredYears counts the years the Life has paid social insurance (ADR 0034); a retirement card that promises a
	// pension reads it.
	InsuredYears int `expr:"insured_years"`
	// IncomeFifth is the income fifth the household was born in (1 = poorest … 5 = richest): the family business drawn
	// at birth reads it (2026-12-03 playtest: the poorest fifth was born into a rice mill).
	IncomeFifth int `expr:"income_fifth"`
	// PeakWealth is the highest Wealth the Life has had since the age of 18: "poor all life" reads it, not the
	// Wealth of the last years (2026-12-01 playtest: a monk well paid at fifty was told it had lived poor).
	PeakWealth int `expr:"peak_wealth"`
	// Abroad is true while the Life lives outside its Territory of birth.
	Abroad bool `expr:"abroad"`
	// Homesickness (ADR 0032, homesick.yml), all zero while the Life lives in its Territory of birth: Homesick is the
	// score 0–100; HomeVisit the years since the Life last went home or, if it never did, since it arrived here;
	// HomeNear is true when home is another Territory of the same Country; HomeClosed is the id of the closure that
	// shuts the way home now ("" while it is open).
	Homesick   int    `expr:"homesick"`
	HomeVisit  int    `expr:"home_visit"`
	HomeNear   bool   `expr:"home_near"`
	HomeClosed string `expr:"home_closed"`
	// InSchool, InService (military service: an army_service job or the in_service fact), InPrison (the in_prison
	// fact) and InCare (a care home) say what the Life is doing this year (ADR 0013, ADR 0015).
	InSchool  bool `expr:"in_school"`
	InService bool `expr:"in_service"`
	InPrison  bool `expr:"in_prison"`
	InCare    bool `expr:"in_care"`
	// Home is the household context: who lives with the Life this year (ADR 0013).
	Home Home `expr:"home"`
	// The material world by era (ADR 0013 decision 5). HomeHas says what the Life's home has now: electricity, tv,
	// fridge, computer, landline, mobile, phone (either), internet, video_call (internet on a phone or computer).
	// Bank is a formal account, StockMarket an exchange open to private buyers in the Territory-year, StateHousing
	// that the state allocates urban housing.
	HomeHas      map[string]bool `expr:"home_has"`
	Bank         bool            `expr:"bank"`
	StockMarket  bool            `expr:"stock_market"`
	StateHousing bool            `expr:"state_housing"`
	// Late life (ADR 0013 decision 6). Retired: the Life has left work. RetireAge is the legal retirement age in the
	// Territory-year and EarlyAge the first age of early retirement (RetireAge less late_life.retirement.early_years).
	// Pension is true when a rule of occupations.yml `retirement` covers the Polity and year (a pension system
	// exists), so retirement cards read the table instead of listing Polities. Savings and Debt are the Life's cash and debts in years of the Territory-year's median income. OldestParent is
	// the age of the oldest living mother or father (0 without one), GrownChildren the living children of 18 and over
	// and ChildBond the closest of them (attachment 0-100, 0 without one).
	Retired   bool `expr:"retired"`
	RetireAge int  `expr:"retire_age"`
	EarlyAge  int  `expr:"early_age"`
	Pension   bool `expr:"pension"`
	// PensionDue is true when the Life has paid social insurance long enough for a contributory pension (ADR 0034):
	// a card that promises a pension to live on reads it, not `pension` (2026-12-01 playtest: a monk with 16 of 20
	// years was told "Lương hưu đủ để sống" and retired to nothing).
	PensionDue bool    `expr:"pension_due"`
	Savings    float64 `expr:"savings"`
	// CareCost is the yearly cost of each illness care (life.yml illness.care) the Life would pay in the Territory
	// and year, in years of the median income after public health care: cards gate the costly care on savings.
	CareCost      map[string]float64 `expr:"care_cost"`
	Debt          float64            `expr:"debt"`
	OldestParent  int                `expr:"oldest_parent"`
	GrownChildren int                `expr:"grown_children"`
	ChildBond     int                `expr:"child_bond"`
	// AssistedDying is true when assisted dying is lawful where and when this Life lives (life.yml `assisted_dying`).
	// A Life lives in a lawful place or not by a fixed draw, so the answer never flips between two reads in a year.
	AssistedDying bool `expr:"assisted_dying"`
	// DeathAge and DeathCause: in the Afterlife, the age the last Life died at and its cause of death (life.yml
	// ids). The Afterlife env also fills Territory (where that Life ended) and Origin (its Territory of birth). A
	// Life leaves the two death fields empty.
	DeathAge   int    `expr:"death_age"`
	DeathCause string `expr:"death_cause"`
}

// Home is the derived view of who lives with the Life, read in `when` as home.with, home.parents,
// home.partner and home.children_here.
type Home struct {
	With         []string `expr:"with"`          // roles of the living Figures under the same roof, one entry per Figure
	Parents      int      `expr:"parents"`       // living parents under the same roof
	Partner      string   `expr:"partner"`       // "none", "dating", "spouse" or "apart" (a partner or spouse living elsewhere)
	ChildrenHere int      `expr:"children_here"` // living children under the same roof
}

// MoveToOrigin is the `move_to` value that sends a Life back to its Territory of birth (a return or a deportation).
const MoveToOrigin = "origin"

// Life is the shared configuration of a Life (life.yml).
type Life struct {
	Modifiers        MortalityModifiers `yaml:"mortality_modifiers"`
	StartStats       map[string]int     `yaml:"start_stats"`
	StartSkill       int                `yaml:"start_skill"`
	NominalUnits2010 map[string]float64 `yaml:"nominal_units_2010"` // estimated local units per international dollar
	Debt             *Debt              `yaml:"debt"`
	Household        Household          `yaml:"household"`
	// HeatCooling is how much Heat disappears every year.
	HeatCooling int `yaml:"heat_cooling"`
	// Adaptation fades Happiness and Relations back toward a baseline shaped by lasting state (ADR 0013). Optional.
	Adaptation  *Adaptation `yaml:"adaptation"`
	EventChance float64     `yaml:"event_chance"`
	// PursuitWeight raises the draw weight of the cards of the Life's Pursuits; optional (no boost without it).
	PursuitWeight *PursuitWeight    `yaml:"pursuit_weight"`
	BirthText     string            `yaml:"birth_text"`
	DeathText     string            `yaml:"death_text"`
	DeathCauses   map[string]string `yaml:"death_causes"`
	Deeds         []string          `yaml:"deeds"` // ids of the neutral Deeds events may record
	Figures       FigureConfig      `yaml:"figures"`
	Explain       Explain           `yaml:"explain"`
	// Moments configures the per-year Moment stream; SystemLines holds the templates of the lines the engine
	// builds from data. Both are optional: without them a Life has neither.
	Moments     *MomentConfig `yaml:"moments"`
	SystemLines *SystemLines  `yaml:"system_lines"`
	// Repetition keeps the same lines and cards from coming again and again (ADR 0013); optional.
	Repetition *Repetition `yaml:"repetition"`
	// Illness configures the illness arcs (illness.go); optional.
	Illness Illness `yaml:"illness"`
	// LateLife holds the rates of retirement and the will (late_life.go); the debt endgame is part of `debt`.
	LateLife LateLife `yaml:"late_life"`
	// AssistedDying is the law and the offer of assisted dying (safety.go); optional.
	AssistedDying AssistedDying `yaml:"assisted_dying"`
	// Endowment spreads the starting Health and Knowledge between Lives; Ageing lowers their ceiling with age
	// (ageing.go, ADR 0036). Both optional.
	Endowment *Endowment `yaml:"endowment"`
	Ageing    *Ageing    `yaml:"ageing"`
}

// PursuitWeight multiplies the weight, in the year's ordinary random draw, of a card whose `pursuits` names the
// main Pursuit (Main) or only the secondary one (Secondary). Major cards and Moments are not touched.
type PursuitWeight struct {
	Main      float64 `yaml:"main"`
	Secondary float64 `yaml:"secondary"`
}

// Household configures the family's money, kept apart from the Life's own until it leaves home (ADR 0011).
type Household struct {
	LeaveAge      int       `yaml:"leave_age"`
	LeaveHomeGift []float64 `yaml:"leave_home_gift"` // by income fifth, poorest first: years of the median income
	InheritShare  float64   `yaml:"inherit_share"`   // of the household's wealth, shared out when a parent dies
	// LeaveHomeShare caps the gift at this share of the household's wealth (the gift leaves the household).
	LeaveHomeShare float64 `yaml:"leave_home_share"`
	GiftText       string  `yaml:"gift_text"`
	InheritText    string  `yaml:"inherit_text"` // {name} is the parent
}

// FigureConfig drives the persistent roster of Figures.
type FigureConfig struct {
	Max         int     `yaml:"max"`
	ChildChance float64 `yaml:"child_chance"` // yearly unplanned child, while a spouse of child-bearing age is alive, before ContraceptionFrom
	// ChildChanceModern is the yearly unplanned child from the year ContraceptionFrom on; ChildfreeFact is the fact
	// that, once set, stops unplanned children altogether. Children otherwise come by choice (a `figures: [{role: child}]` outcome).
	ChildChanceModern float64 `yaml:"child_chance_modern"`
	ContraceptionFrom int     `yaml:"contraception_from"`
	ChildfreeFact     string  `yaml:"childfree_fact"`
	// Unplanned, when set, replaces ChildChance/ChildChanceModern for the unplanned child: a yearly chance of an
	// unintended pregnancy by Territory and year, which plans a card (the choice is the player's) instead of a
	// birth (ADR 0037). Optional.
	Unplanned   *Unplanned `yaml:"unplanned"`
	MaxChildren int        `yaml:"max_children"`
	// YoungerSibling is the yearly chance that the mother has another child while the Life is a child (before and
	// from ContraceptionFrom), so the roster gains younger brothers and sisters; none past MotherMaxAge.
	YoungerSibling       float64 `yaml:"younger_sibling_chance"`
	YoungerSiblingModern float64 `yaml:"younger_sibling_chance_modern"`
	MotherMaxAge         int     `yaml:"mother_max_age"`
	BetrayBelow          int     `yaml:"betray_below"` // accomplices with loyalty under this may betray
	BetrayChance         float64 `yaml:"betray_chance"`
	BetrayHeat           int     `yaml:"betray_heat"` // Heat a betrayal adds, less as Heat nears 100 (scaled by 100−Heat)
	// BetrayCooldown is the years after a betrayal before another accomplice may turn: high Heat erodes loyalty, so
	// without it one betrayal fed the next and pinned Heat at 100 for decades (2026-11-30 playtest).
	BetrayCooldown int         `yaml:"betray_cooldown"`
	Texts          FigureTexts `yaml:"texts"`
	// Kin is the closeness model: drift, best friend, grief, remembrance, twins and names (kin.go).
	Kin KinConfig `yaml:"kin"`
	// Work is the work of the people around a Life and the shared purse of a marriage (kinwork.go, ADR 0023).
	Work *FigureWork `yaml:"work"`
}

// FigureTexts are player-facing lines; {name} is replaced by the Figure's name.
type FigureTexts struct {
	Death string `yaml:"death"`
	// DeathAs is the death line per role, so the ledger says who the person was ("Cha bạn, {name}, qua đời.");
	// a role without one uses Death.
	DeathAs  map[string]string `yaml:"death_as"`
	Betrayal string            `yaml:"betrayal"`
	Child    string            `yaml:"child"`
	Sibling  string            `yaml:"sibling"` // a younger brother or sister is born
	Meet     string            `yaml:"meet"`
	// MeetAs is the meeting line per role, so the ledger says who the newcomer is ("Bạn quen {name}, một người có
	// thế lực."); a role without one uses Meet.
	MeetAs map[string]string `yaml:"meet_as"`
}

// MeetLine is the ledger line for meeting a Figure of the role.
func (t FigureTexts) MeetLine(role, name string) string {
	line := t.Meet
	if as := t.MeetAs[role]; as != "" {
		line = as
	}
	return strings.ReplaceAll(line, "{name}", name)
}

// Explain builds the one-line explanation shown after a roll.
type Explain struct {
	Prefix string `yaml:"prefix"` // e.g. "Vì"
	Sep    string `yaml:"sep"`
	Luck   string `yaml:"luck"` // used when no modifier applied
}

// MortalityModifiers scale the Territory–year death hazard for an individual Life.
type MortalityModifiers struct {
	// IncomeExponent: the hazard of an income fifth is proportional to (its income relative to the
	// mean)^−IncomeExponent, normalised over the five fifths.
	IncomeExponent float64 `yaml:"income_exponent"`
	// Standing is the relative hazard of each Birth Standing, normalised over the Territory–year's shares.
	Standing map[string]float64 `yaml:"standing"`
	// SocialTies raises the hazard of a Life with few ties after FromAge (optional, illness.go).
	SocialTies *SocialTies `yaml:"social_ties"`
}

// Outcome is a weighted result.
type Outcome struct {
	AssetLoss    []string       `yaml:"asset_loss"`
	BusinessLoss []string       `yaml:"business_loss"`
	Weight       float64        `yaml:"weight"`
	Text         string         `yaml:"text"`
	Effects      Effects        `yaml:"effects"`
	Skills       map[string]int `yaml:"skills"` // Skill deltas
	Then         string         `yaml:"then"`   // id of a follow-up event (next year)
	// Bad marks an unfavourable outcome; the share of Bad weight is the choice's risk.
	Bad bool `yaml:"bad"`
	// Odds modify Weight from Skills, stats, Heat, Underworld ties and the Territory–year.
	Odds []Odds `yaml:"odds"`
	// Deeds are recorded neutrally in the Life for later Judgment (ADR 0002).
	Deeds   []string    `yaml:"deeds"`
	Figures []FigureAdd `yaml:"figures"`
	// Faith is a Conversion: the Life now holds this Faith.
	Faith string `yaml:"faith"`
	// Branch is the denomination a Conversion joins (default: the main branch of the Faith in the Territory).
	Branch string `yaml:"branch"`
	// Atheism is the confirmed, deliberate rejection of every Faith: the Life ends in Dissolution.
	Atheism    bool   `yaml:"atheism"`
	Employment string `yaml:"employment"` // demote, dismiss, quit (leave of one's own will) or search (open the job board)
	// Join puts the Life into an Occupation at a rank (or the highest rank below it that is open), as an accepted
	// job offer would: a card that promises a post (a conscript kept on in the army) keeps its word.
	Join       *JoinHook `yaml:"join"`
	Credential string    `yaml:"credential"`
	MoveTo     string    `yaml:"move_to"` // destination Territory of a successful move
	// Residence moves the Life within its Territory: "urban" (to town, leaving a farm job) or "rural" (ADR 0027).
	Residence string `yaml:"residence"`
	// Karma writes a debt into the Soul's Karma Ledger or settles one (ADR 0028).
	Karma *KarmaHook `yaml:"karma"`
	// Imprint is an Imprint the Life earns; it acts from the next Life on (ADR 0030). Life cards only.
	Imprint string `yaml:"imprint"`
	// World shifts the Soul's World Line in the Territory the Life lives in (ADR 0031, future.go).
	World *WorldHook `yaml:"world"`
	// VisitHome is a trip home of a Life living away (ADR 0032): `home_visit` counts again from this year. Life cards
	// only, on a choice whose `when` (or its card's) reads home_closed, so no one goes home while the way is shut.
	VisitHome bool `yaml:"visit_home"`
	// Facts sets and clears Life facts; Plan schedules a card for a later year; Pursuit sets the Pursuit;
	// Partner adds, promotes or ends a partnership (ADR 0012).
	Facts   *FactHook    `yaml:"facts"`
	Plan    *PlanHook    `yaml:"plan"`
	Pursuit *PursuitHook `yaml:"pursuit"`
	Partner *PartnerHook `yaml:"partner"`
	// Kin changes the attachment of the closest living Figure of a role, or estranges or reconciles with them.
	Kin []KinHook `yaml:"kin"`
	// Business sells, closes or opens a business (arc extensions, business.go).
	Business *BusinessHook `yaml:"business"`
	// Retire ends or changes the working life: "retire", "forced" or "part_time" (late_life.go).
	Retire string `yaml:"retire"`
	// Office enters, promotes, demotes or ends the Life's Office (ADR 0017, offices.go).
	Office *OfficeHook `yaml:"office"`
	// Death ends the Life with this cause right after the choice. Only "assisted_dying" is allowed, and only on a
	// card whose `when` makes it lawful and age-gated (checkAssistedDying).
	Death string `yaml:"death"`
}

// Choice is one option of a decision card.
type Choice struct {
	ID    string `yaml:"id"`
	Label string `yaml:"label"`
	// When hides the choice unless the condition holds, so a card offers only the options that are real for the
	// Life. At least one choice of a card has no `when`.
	When     string    `yaml:"when"`
	Outcomes []Outcome `yaml:"outcomes"`
	// Business, only `manage`, acts when the choice is taken, before its outcome is drawn: "file the visa and leave a
	// manager in charge" keeps the shop whatever the visa answer.
	Business *BusinessHook `yaml:"business"`
	// Detail is a line under the label, set by the loader only (an emigration route's needs).
	Detail string `yaml:"-"`
	when   *vm.Program
}

// Available reports whether the choice is offered to a Life in env.
func (c *Choice) Available(env Env) bool { return matches(c.when, env) }

// Event is either automatic (Outcomes) or a decision card (Choices).
type Event struct {
	CardMeta `yaml:",inline"`
	ID       string `yaml:"id"`
	Title    string `yaml:"title"`
	Text     string `yaml:"text"`
	When     string `yaml:"when"`
	// Pursuits: the event needs one of them as main or secondary Pursuit (empty = any).
	Pursuits     []string `yaml:"pursuits"`
	DebtDecision bool     `yaml:"debt_decision"` // choices are supplied by the Life's loan terms
	// Realms: an Afterlife event, drawn only while the Soul is in one of them (empty = a Life event).
	Realms []string `yaml:"realms"`
	// Scenario: the card belongs to a World Line scenario and is drawn only while it is active in the Life's Territory.
	Scenario string  `yaml:"scenario"`
	Weight   float64 `yaml:"weight"`
	Once     bool    `yaml:"once"`
	// Recurring keeps the card's full weight after the Soul has met it (no repetition.seen_weight): a card meant to
	// come back while its condition holds, such as the law at the door while Hiềm nghi stays high.
	Recurring bool `yaml:"recurring"`
	// Small marks an everyday choice of low stakes: per Life only repetition.small.cap of them are drawn, spaced by its cooldown.
	Small bool `yaml:"small"`
	// Remember: when the card comes again it shows the previous answer first, and auto mode takes it.
	Remember bool `yaml:"remember"`
	// Salience "major" marks a defining event of its Territory and period (a war, a land reform, a collapse): in a
	// year where one is eligible the draw takes it before any ordinary card and skips the event-chance roll, so it
	// reaches every Life it touches. A major card must be `once`, so a Life meets only a few of them.
	// Salience "passage" marks a rite of passage of an ordinary Life (a school entrance, an entrance exam): it skips
	// the event-chance roll too and comes in the first year its `when` holds (after a due plan and a major card), so
	// its window alone decides when it comes. A passage card must be `once`; a retake comes from its own `plan`.
	Salience string `yaml:"salience"`
	// Planned: the card is never drawn at random, only as a follow-up (`then`) or a planned card (`plan`), and
	// only when its `when` holds then (a follow-up whose premise went away, such as a partner who died, is dropped).
	Planned  bool      `yaml:"planned"`
	Outcomes []Outcome `yaml:"outcomes"`
	Choices  []Choice  `yaml:"choices"`
	// Still drops a card that was queued (then) or scheduled (plan) for a later year if it no longer holds when the card
	// comes due, for example a residence card for a Life that has since gone home. Random draws use When instead.
	Still string `yaml:"still"`

	program  *vm.Program
	still    *vm.Program
	confine  confinement     // the confinement conditions its `when` reads (ADR 0015)
	bucket   *bucket         // the Territory and years of its brief, nil without one
	jobRanks map[string]int  // earliest rank that can draw this card, by Occupation
	routes   map[string]bool // the choices the route table added (RouteBoardID only)
}

// bucket is the Territory and year span (both ends included) of a brief "<territory>/<from>-<to>".
type bucket struct {
	territory string
	from, to  int
	natives   []string // the brief's Territories of birth, empty for all (Brief.Natives)
}

// bucketOf builds the bucket of a brief id "<territory>/<from>-<to>" with its natives.
func (b *Bundle) bucketOf(brief, terr string, from, to int) *bucket {
	bk := &bucket{territory: terr, from: from, to: to}
	if br := b.briefs[brief]; br != nil {
		bk.natives = br.Natives
	}
	return bk
}

// InBucket reports whether the event may be drawn in this Territory and year: a card that follows a brief
// belongs to that brief's Territory and period. It is a cheap test the engine runs before the when expression,
// so history cards of other buckets cost almost nothing however many there are. True for a card with no brief.
func (e *Event) InBucket(territory string, year int) bool {
	return e.bucket == nil || e.bucket.territory == territory && year >= e.bucket.from && year <= e.bucket.to
}

// ForOrigin reports whether a Life born in origin may draw the card: a card of a brief written for its natives is
// for Lives born there, unless it is a defining (major) event, which reaches everyone living there.
func (e *Event) ForOrigin(origin string) bool {
	return e.bucket == nil || len(e.bucket.natives) == 0 || e.Salience == SalienceMajor || slices.Contains(e.bucket.natives, origin)
}

// InTerritory reports whether the card can be drawn in territory in some year (a card without a brief always can).
func (e *Event) InTerritory(territory string) bool {
	return e.bucket == nil || e.bucket.territory == territory
}

// InOccupation reports whether a rank card is available to the current Occupation.
func (e *Event) InOccupation(id string, rank int) bool {
	if len(e.jobRanks) == 0 {
		return true
	}
	first, ok := e.jobRanks[id]
	return ok && rank >= first
}

// StillHolds reports whether a queued or scheduled card is still meaningful for env (true without a `still`).
func (e *Event) StillHolds(env Env) bool { return matches(e.still, env) }

// Eligible reports whether the event's condition holds for env, an Env. A scan over many cards passes one Env
// boxed once as `any`: boxing the large struct for every card dominated the cost of a year.
func (e *Event) Eligible(env any) (bool, error) {
	if e.program == nil {
		return true, nil
	}
	out, err := run(e.program, env)
	if err != nil {
		return false, fmt.Errorf("event %q: %w", e.ID, err)
	}
	ok, _ := out.(bool)
	return ok, nil
}

// Bundle is all content, loaded and validated.
type Bundle struct {
	Version   string // content hash, stored with the Life so it can be reproduced
	Life      Life
	World     *World
	Afterlife *Afterlife
	Scene     *SceneVocab // the scene vocabulary and what scenes are inferred from
	Pursuits  []*Pursuit  // in file order; exactly one is the default
	Events    []*Event    // ordered by id so results are deterministic
	Moments   []*Moment   // ordered by id (content/moments/*.yml)
	// AfterlifeMoments are the passive lines of a Realm year, ordered by id (content/moments/afterlife_*.yml).
	AfterlifeMoments []*AfterlifeMoment
	Scenarios        []*Scenario           // the authored futures of 2025–2075, in file order (the World Line draw reads it)
	ShiftLines       ShiftLines            // the year lines of a World Line Shift (future/scenarios.yml, ADR 0031)
	Routes           *RouteBook            // the emigration route table (routes.yml, ADR 0016), nil without one
	Offices          *OfficeBook           // the Office ladders by Polity (offices.yml, ADR 0017), nil without one
	Disasters        *DisasterBook         // hard years by Territory: sourced disasters and bad seasons (disasters.yml, ADR 0027)
	Karma            map[string]*KarmaKind // the Karma Ledger's kinds of debt (karma.yml, ADR 0028)
	questIDs         map[string]bool       // every quest id of the Roles and Imprints (unique: a step's card id carries it)
	WorldBirths      *WorldBirths          // the world's births per year, for the birth page's odds line (world_births.yml)
	Rites            []*Rite               // the yearly duties of kin where ancestors are honoured (rites.yml, ADR 0029)
	Homesick         *Homesick             // homesickness and the closures of the way home (homesick.yml, ADR 0032), nil without one
	byID             map[string]*Event
	majors           []*Event // the Life events with Salience "major", ordered by id
	briefs           map[string]*Brief
	notePeriods      map[string][]notePeriod
	names            map[string]*nameBook
	Occupations      []*Occupation
	Investment       Investment
	Retirement       []RetirementRule
	JobSearch        JobSearch // the odds and lines of a job search (occupations.yml `job_search`)
	occupations      map[string]*Occupation
	Credentials      []*Credential
	Facts            FactConfig   // the declared Life facts and the household and partner settings (facts.yml)
	Safety           SafetyPolicy // heavy-content policy (safety.yml)
	Help             HelpLines    // help lines by Territory (helplines.yml)
	heavyMoments     map[string][]string
	Focuses          []*Focus       // age-banded Focus sets (focuses.yml)
	FocusStatuses    []*FocusStatus // context lines of a Life without an Occupation
	credentials      map[string]*Credential
}

// Event looks an event up by id.
func (b *Bundle) Event(id string) *Event { return b.byID[id] }

// JoinHook is the `join` outcome hook: the Occupation and (optionally) the rank id the Life starts at.
type JoinHook struct {
	Occupation string `yaml:"occupation"`
	Rank       string `yaml:"rank"`
}

// AdvanceAction is the action-log entry of an Afterlife stretch played to its cap without a decision. A replay reads
// it as that entry wherever it stands, so no choice may use it as its id.
const AdvanceAction = "advance"

// SalienceMajor is the Salience of a defining event that must reach every Life it touches.
const SalienceMajor = "major"

// Majors lists the Life events with Salience "major", ordered by id.
func (b *Bundle) Majors() []*Event { return b.majors }

// SaliencePassage is the Salience of a rite of passage that comes in the first year its window opens.
const SaliencePassage = "passage"

// SaliencePressing is the Salience of a Life card that, while its `when` holds, is taken before the ordinary cards in
// any year the event-chance roll draws a card (the law at the door of a Life whose Hiềm nghi stays high): a weight
// alone drowned among thousands of open cards (2026-12-01 playtest).
const SaliencePressing = "pressing"

// KeepDraws narrows every random card draw (Life, major and Afterlife cards) to the events keep accepts. The other
// events still resolve by id, so plans, follow-ups, diagnoses and debt cards keep working. Engine tests use it to
// run on a fixture catalogue that adding shipped content never changes (ADR 0014).
func (b *Bundle) KeepDraws(keep func(*Event) bool) {
	drop := func(e *Event) bool { return !keep(e) }
	b.Events = slices.DeleteFunc(slices.Clone(b.Events), drop)
	b.majors = slices.DeleteFunc(slices.Clone(b.majors), drop)
}

// Load reads content from fsys (rooted at the content/ directory). It returns a joined error on any problem.
func Load(fsys fs.FS) (*Bundle, error) {
	var errs []error
	add := func(file string, err error) { errs = append(errs, fmt.Errorf("%s: %w", file, err)) }

	b := &Bundle{byID: map[string]*Event{}}

	files, err := collect(fsys)
	if err != nil {
		return nil, err
	}
	b.Version = version(files)

	// life.yml
	if raw, ok := files["life.yml"]; !ok {
		add("life.yml", errors.New("file missing"))
	} else if err := decode(raw, &b.Life); err != nil {
		add("life.yml", err)
	}

	b.World = loadWorld(files, add)
	b.loadSafety(files["safety.yml"], files["helplines.yml"], add)
	b.loadFacts(files["facts.yml"], func(err error) { add("facts.yml", err) })
	b.loadRoutes(files["routes.yml"], func(err error) { add("routes.yml", err) })
	b.loadDisasters(files["disasters.yml"], func(err error) { add("disasters.yml", err) })
	b.loadKarma(files["karma.yml"], func(err error) { add("karma.yml", err) })
	b.loadWorldBirths(files["world_births.yml"], func(err error) { add("world_births.yml", err) })
	b.loadRites(files["rites.yml"], func(err error) { add("rites.yml", err) })
	b.loadHomesick(files["homesick.yml"], func(err error) { add("homesick.yml", err) })
	b.loadNames(files, add)
	b.loadFuture(files, add)
	b.loadBriefs(files, add)
	b.loadScene(files, add)
	b.loadAfterlife(files, add)
	rawP, okP := files["pursuits.yml"]
	b.loadPursuits(rawP, okP, func(err error) { add("pursuits.yml", err) })
	b.loadCredentials(files["credentials.yml"], func(err error) { add("credentials.yml", err) })
	b.loadFocuses(files["focuses.yml"], func(err error) { add("focuses.yml", err) })
	b.loadOccupations(files["occupations.yml"], func(err error) { add("occupations.yml", err) })
	b.loadInvestment(files["investment.yml"], func(err error) { add("investment.yml", err) })
	b.loadOffices(files["offices.yml"], func(err error) { add("offices.yml", err) })
	b.checkOfficeGates(func(err error) { add("offices.yml", err) })
	b.checkGateParentWork(func(err error) { add("afterlife/", err) })
	b.checkScene(add)
	for _, id := range StandingIDs {
		if m, ok := b.Life.Modifiers.Standing[id]; !ok || m <= 0 {
			add("life.yml", fmt.Errorf("mortality_modifiers.standing.%s must be > 0", id))
		}
	}
	if b.Life.Modifiers.IncomeExponent < 0 {
		add("life.yml", errors.New("mortality_modifiers.income_exponent must be >= 0"))
	}
	if b.Life.EventChance < 0 || b.Life.EventChance > 1 {
		add("life.yml", fmt.Errorf("event_chance %v is outside [0,1]", b.Life.EventChance))
	}
	if pw := b.Life.PursuitWeight; pw != nil && (!(pw.Main >= 1 && pw.Main <= 20) || !(pw.Secondary >= 1 && pw.Secondary <= pw.Main)) {
		add("life.yml", fmt.Errorf("pursuit_weight must hold 1 <= secondary <= main <= 20, got main %v secondary %v", pw.Main, pw.Secondary))
	}
	for _, s := range Stats {
		lo, hi := StatRange(s)
		if v, ok := b.Life.StartStats[s]; !ok || v < lo || v > hi {
			add("life.yml", fmt.Errorf("start_stats missing or outside [%d,%d]: %s", lo, hi, s))
		}
	}
	b.checkLife(add)
	b.checkRepetition(add)
	for s := range b.Life.StartStats {
		if !validStat(s) {
			add("life.yml", fmt.Errorf("start_stats: unknown stat %q", s))
		}
	}

	// events/*.yml
	names := make([]string, 0)
	for name := range files {
		if strings.HasPrefix(name, "events/") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	type src struct {
		file string
		ev   *Event
	}
	var all []src
	decodedEvents, decodeErrs := decodeFiles[[]*Event](files, names)
	for i, name := range names {
		evs := decodedEvents[i]
		if err := decodeErrs[i]; err != nil {
			add(name, err)
			continue
		}
		for _, e := range evs {
			if e.ID == "" {
				add(name, errors.New("event is missing an id"))
				continue
			}
			if _, dup := b.byID[e.ID]; dup {
				add(name, fmt.Errorf("event %q has a duplicate id", e.ID))
				continue
			}
			b.byID[e.ID] = e
			all = append(all, src{name, e})
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ev.ID < all[j].ev.ID })
	b.attachRoutes(func(err error) { add("routes.yml", err) })
	for _, s := range all {
		b.Events = append(b.Events, s.ev)
		if s.ev.Salience == SalienceMajor && len(s.ev.Realms) == 0 {
			b.majors = append(b.majors, s.ev)
		}
		for _, err := range b.checkEvent(s.ev) {
			add(s.file, err)
		}
		if err := checkOfficePlaceholder(s.ev); err != nil {
			add(s.file, err)
		}
	}
	b.checkSpendHooks(add)
	b.checkDebtHooks(add)
	b.checkImprintLines(add)
	if u := b.Life.Figures.Unplanned; u != nil {
		if e := b.byID[u.Event]; e == nil || !e.Planned || len(e.Choices) == 0 || len(e.Realms) > 0 {
			add("life.yml", fmt.Errorf("figures.unplanned.event %q must be a planned Life decision card", u.Event))
		}
	}
	for role, id := range b.Life.Figures.Kin.DeathCards {
		if e := b.byID[id]; !slices.Contains(Roles, role) || e == nil || len(e.Choices) == 0 && len(e.Outcomes) == 0 || len(e.Realms) > 0 {
			add("life.yml", fmt.Errorf("figures.kin.death_cards[%s]: %q is not a known role and Life event", role, id))
		}
	}
	b.checkAssistedDyingConfig(add)
	b.loadMoments(files, add)
	b.loadAfterlifeMoments(files, add)
	b.checkMomentConfig(add)
	b.checkIllness(add)
	b.checkLateLife(add)
	b.checkSocialTies(add)
	b.linkRankCards(func(err error) { add("occupations.yml", err) })
	if b.Life.Debt != nil {
		for _, id := range []string{DebtOfferID, DebtDueID} {
			if event := b.Event(id); event == nil || !event.DebtDecision {
				add("life.yml", fmt.Errorf("debt needs event %q with debt_decision", id))
			}
		}
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return b, nil
}

func (b *Bundle) checkEvent(e *Event) []error {
	var errs []error
	bad := func(format string, a ...any) {
		errs = append(errs, fmt.Errorf("event %q: "+format, append([]any{e.ID}, a...)...))
	}
	errs = append(errs, b.checkMeta(fmt.Sprintf("event %q", e.ID), e.CardMeta)...)
	errs = append(errs, b.checkHeavy(fmt.Sprintf("event %q", e.ID), e.Heavy, len(e.Choices) > 0, eventLines(e))...)
	errs = append(errs, b.checkAssistedDying(e)...)
	if e.Weight <= 0 {
		bad("weight must be > 0")
	}
	if strings.Contains(e.ID, ":") {
		bad("id must not contain ':'")
	}
	for _, id := range e.Pursuits {
		if b.Pursuit(id) == nil {
			bad("broken reference pursuits=%q", id)
		}
	}
	if e.Scenario != "" && b.Scenario(e.Scenario) == nil {
		bad("broken reference scenario=%q", e.Scenario)
	}
	for _, id := range e.Realms {
		if b.Afterlife.Realm(id) == nil {
			bad("broken reference realms=%q", id)
		}
	}
	if e.When != "" {
		p, err := compileCond(e.When)
		if err != nil {
			bad("when expression %q is invalid: %v", e.When, err)
		}
		e.program = p
		e.confine = confinementOf(e.When)
		errs = append(errs, b.checkFactRefs(fmt.Sprintf("event %q when", e.ID), e.When)...)
	}
	switch {
	case e.Salience == "":
	case e.Salience != SalienceMajor && e.Salience != SaliencePassage && e.Salience != SaliencePressing:
		bad("salience %q must be %q, %q, %q or empty", e.Salience, SalienceMajor, SaliencePassage, SaliencePressing)
	case e.Salience == SaliencePressing && (e.Planned || e.DebtDecision || len(e.Realms) > 0):
		bad("a pressing card is a Life card of the open draw, neither planned nor a debt decision")
	case e.Salience == SaliencePressing:
	case !e.Once || e.Planned || e.DebtDecision:
		bad("a %s card must be once, and neither planned nor a debt decision", e.Salience)
	case e.Salience == SaliencePassage && len(e.Realms) > 0:
		bad("a passage card belongs to a Life, not to the Afterlife")
	}
	if e.Still != "" {
		e.still = compileEnv(e.Still, func(err error) { bad("still expression %q is invalid: %v", e.Still, err) })
		errs = append(errs, b.checkFactRefs(fmt.Sprintf("event %q still", e.ID), e.Still)...)
	}
	if terr, period, ok := strings.Cut(e.Brief, "/"); ok {
		from, to, _ := strings.Cut(period, "-")
		f, err1 := strconv.Atoi(from)
		t, err2 := strconv.Atoi(to)
		if err1 != nil || err2 != nil {
			bad("brief %q must be <territory>/<from>-<to>", e.Brief)
		} else {
			e.bucket = b.bucketOf(e.Brief, terr, f, t)
		}
	}
	switch {
	case e.ID == JobOfferID:
		if e.When != "false" || len(e.Choices) != 1 || e.Choices[0].ID != JobDeclineID ||
			len(e.Outcomes) != 0 || len(e.Realms) != 0 || e.DebtDecision {
			bad("job_offer requires when: 'false', the job_decline choice, and no outcomes or Realms")
		}
	case e.ID == BusinessOfferID:
		if e.When != "false" || len(e.Choices) != 1 || e.Choices[0].ID != BusinessDeclineID ||
			len(e.Outcomes) != 0 || len(e.Realms) != 0 || e.DebtDecision {
			bad("business_offer requires when: 'false', the business_decline choice, and no outcomes or Realms")
		}
	case e.DebtDecision:
		if (e.ID != DebtOfferID && e.ID != DebtDueID) || len(e.Outcomes) != 0 ||
			len(e.Choices) != 0 || len(e.Realms) != 0 || e.Title == "" || e.Text == "" {
			bad("debt_decision requires a loan card id, title and text and no authored outcomes or choices")
		}
	case len(e.Outcomes) > 0 && len(e.Choices) > 0:
		bad("must have either outcomes or choices, not both")
	case len(e.Outcomes) == 0 && len(e.Choices) == 0:
		bad("needs outcomes or choices")
	}
	for i := range e.Outcomes {
		errs = append(errs, b.checkOutcome(e, fmt.Sprintf("outcomes[%d]", i), &e.Outcomes[i])...)
		if e.Outcomes[i].VisitHome && !strings.Contains(e.When, "home_closed") {
			bad("an outcome with visit_home needs a card when that reads home_closed (ADR 0032)")
		}
	}
	seen := map[string]bool{}
	open := 0
	for i := range e.Choices {
		c := &e.Choices[i]
		if slices.ContainsFunc(c.Outcomes, func(o Outcome) bool { return o.VisitHome }) &&
			!strings.Contains(c.When, "home_closed") && !strings.Contains(e.When, "home_closed") {
			bad("choice %q goes home (visit_home): its when or the card's must read home_closed (ADR 0032)", c.ID)
		}
		if c.ID == "" || seen[c.ID] || strings.Contains(c.ID, ":") {
			bad("choice has a missing or duplicate id %q", c.ID)
		}
		if c.ID == AdvanceAction {
			bad("choice id %q is reserved for the action log (a replay would skip the choice)", c.ID)
		}
		seen[c.ID] = true
		if c.When == "" {
			open++
		} else {
			c.when = compileEnv(c.When, func(err error) { bad("choice %q when expression %q is invalid: %v", c.ID, c.When, err) })
			errs = append(errs, b.checkFactRefs(fmt.Sprintf("event %q choice %q when", e.ID, c.ID), c.When)...)
		}
		if len(c.Outcomes) == 0 {
			bad("choice %q has no outcomes", c.ID)
		}
		if c.Business != nil && !(c.Business.Manage && !c.Business.Sell && !c.Business.Close && c.Business.Open == "") {
			bad("choice %q: a choice's business hook may only be manage", c.ID)
		}
		for i := range c.Outcomes {
			errs = append(errs, b.checkOutcome(e, fmt.Sprintf("choices[%s].outcomes[%d]", c.ID, i), &c.Outcomes[i])...)
		}
	}
	if len(e.Choices) > 0 && open == 0 {
		bad("needs a choice without when, so the card is never empty")
	}
	return errs
}

func (b *Bundle) checkOutcome(e *Event, where string, o *Outcome) []error {
	eventID := e.ID
	var errs []error
	if o.Residence != "" && (len(e.Realms) != 0 || o.Residence != "urban" && o.Residence != "rural" || o.MoveTo != "") {
		errs = append(errs, fmt.Errorf("event %q %s: residence must be urban or rural, on a Life card without move_to", eventID, where))
	}
	if o.MoveTo != "" && (len(e.Realms) != 0 || o.MoveTo != MoveToOrigin && b.World.Territory(o.MoveTo) == nil) {
		errs = append(errs, fmt.Errorf("event %q %s: move_to %q needs a known Territory and a Life card", eventID, where, o.MoveTo))
	}
	for _, id := range o.AssetLoss {
		if !slices.ContainsFunc(b.Investment.Assets, func(a Asset) bool { return a.ID == id }) {
			errs = append(errs, fmt.Errorf("event %q %s: broken reference asset_loss=%q", eventID, where, id))
		}
	}
	for _, id := range o.BusinessLoss {
		if !slices.ContainsFunc(b.Investment.Businesses, func(b Business) bool { return b.ID == id }) {
			errs = append(errs, fmt.Errorf("event %q %s: broken reference business_loss=%q", eventID, where, id))
		}
	}
	if len(e.Realms) != 0 && len(o.AssetLoss)+len(o.BusinessLoss) != 0 {
		errs = append(errs, fmt.Errorf("event %q %s: ownership effects require a Life card", eventID, where))
	}
	if o.Employment != "" && o.Employment != "demote" && o.Employment != "dismiss" && o.Employment != "quit" && o.Employment != "search" {
		errs = append(errs, fmt.Errorf("event %q %s: unknown employment effect %q", eventID, where, o.Employment))
	}
	if err := b.checkKarmaHook(o.Karma, len(e.Realms) != 0); err != nil {
		errs = append(errs, fmt.Errorf("event %q %s: %w", eventID, where, err))
	}
	if o.Imprint != "" && (b.Afterlife.Imprint(o.Imprint) == nil || len(e.Realms) != 0) {
		errs = append(errs, fmt.Errorf("event %q %s: imprint %q must be a known Imprint, on a Life card", eventID, where, o.Imprint))
	}
	if err := b.checkWorldHook(o.World, len(e.Realms) != 0); err != nil {
		errs = append(errs, fmt.Errorf("event %q %s: %w", eventID, where, err))
	}
	if o.VisitHome && len(e.Realms) != 0 {
		errs = append(errs, fmt.Errorf("event %q %s: visit_home requires a Life card", eventID, where))
	}
	if o.Join != nil {
		if job := b.Occupation(o.Join.Occupation); job == nil {
			errs = append(errs, fmt.Errorf("event %q %s: broken reference join.occupation=%q", eventID, where, o.Join.Occupation))
		} else if o.Join.Rank != "" && !slices.ContainsFunc(job.Ranks, func(r OccupationRank) bool { return r.ID == o.Join.Rank }) {
			errs = append(errs, fmt.Errorf("event %q %s: join.rank %q is not a rank of %q", eventID, where, o.Join.Rank, o.Join.Occupation))
		}
		if len(e.Realms) != 0 {
			errs = append(errs, fmt.Errorf("event %q %s: join requires a Life card", eventID, where))
		}
	}
	if o.Credential != "" && b.Credential(o.Credential) == nil {
		errs = append(errs, fmt.Errorf("event %q %s: broken reference credential=%q", eventID, where, o.Credential))
	}
	if o.Office != nil {
		if err := o.Office.check(b); err != nil {
			errs = append(errs, fmt.Errorf("event %q %s: %w", eventID, where, err))
		}
	}
	if len(e.Realms) != 0 && (o.Employment != "" || o.Credential != "" || o.Office != nil) {
		errs = append(errs, fmt.Errorf("event %q %s: employment effects require a Life card", eventID, where))
	}
	if o.Weight <= 0 {
		errs = append(errs, fmt.Errorf("event %q %s: weight must be > 0", eventID, where))
	}
	// A Life event changes the Life's stats; an Afterlife event the stats of its Realms' Cosmologies.
	validEffect := validStat
	if len(e.Realms) > 0 {
		if o.Effects.Money != 0 {
			errs = append(errs, fmt.Errorf("event %q %s: mortal money effect in an Afterlife event", eventID, where))
		}
		validEffect = func(s string) bool {
			return !slices.ContainsFunc(e.Realms, func(id string) bool {
				r := b.Afterlife.Realm(id)
				c := (*Cosmology)(nil)
				if r != nil {
					c = b.Afterlife.Cosmology(r.Cosmology)
				}
				return c != nil && !slices.Contains(c.StatIDs(), s)
			})
		}
	}
	for s := range o.Effects.Stats {
		if s == StatWealth || !validEffect(s) {
			errs = append(errs, fmt.Errorf("event %q %s: unknown stat %q", eventID, where, s))
		}
	}
	for s := range o.Skills {
		if !slices.Contains(Skills, s) {
			errs = append(errs, fmt.Errorf("event %q %s: unknown skill %q", eventID, where, s))
		}
	}
	for _, d := range o.Deeds {
		if !slices.Contains(b.Life.Deeds, d) {
			errs = append(errs, fmt.Errorf("event %q %s: unknown deed %q", eventID, where, d))
		}
	}
	if o.Then != "" {
		if target := b.byID[o.Then]; target == nil || target.DebtDecision || target.ID == JobOfferID || target.ID == BusinessOfferID {
			errs = append(errs, fmt.Errorf("event %q %s: broken reference then=%q", eventID, where, o.Then))
		}
	}
	if o.Faith != "" && (!slices.Contains(FaithIDs, o.Faith) || o.Faith == "none") {
		errs = append(errs, fmt.Errorf("event %q %s: faith %q is not a Faith a Life can convert to", eventID, where, o.Faith))
	}
	if o.Branch != "" && o.Faith == "" {
		errs = append(errs, fmt.Errorf("event %q %s: branch %q needs a faith (a Conversion)", eventID, where, o.Branch))
	}
	errs = append(errs, b.checkOdds(eventID, where, o)...)
	errs = append(errs, b.checkFigures(eventID, where, o)...)
	errs = append(errs, b.checkHooks(e, where, o)...)
	return errs
}

// checkHooks validates the fact, plan, Pursuit and partner hooks of an outcome. An Afterlife card only sets the
// Realm Pursuit: facts, plans and partnerships belong to a Life.
func (b *Bundle) checkHooks(e *Event, where string, o *Outcome) []error {
	at := fmt.Sprintf("event %q %s", e.ID, where)
	var errs []error
	if len(e.Realms) != 0 && (o.Facts != nil || o.Plan != nil || o.Partner != nil || len(o.Kin) > 0) {
		errs = append(errs, fmt.Errorf("%s: facts, plan and partner hooks require a Life card", at))
	}
	errs = append(errs, b.checkFactHook(at, o.Facts)...)
	errs = append(errs, b.checkPlanHook(at, o.Plan)...)
	errs = append(errs, b.checkPursuitHook(e, at, o.Pursuit)...)
	errs = append(errs, b.checkPartnerHook(at, o.Partner)...)
	errs = append(errs, b.checkKinHooks(at, o.Kin)...)
	if o.Business != nil {
		if err := o.Business.validate(b); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", at, err))
		}
		if len(e.Realms) != 0 {
			errs = append(errs, fmt.Errorf("%s: business effects require a Life card", at))
		}
	}
	if o.Retire != "" && !slices.Contains([]string{RetireFull, RetireForced, RetirePartTime}, o.Retire) {
		errs = append(errs, fmt.Errorf("%s: retire %q is not one of retire, forced, part_time", at, o.Retire))
	}
	if o.Retire != "" && len(e.Realms) != 0 {
		errs = append(errs, fmt.Errorf("%s: the retire hook requires a Life card", at))
	}
	return errs
}

// checkLife validates the Life settings added with the Life systems.
func (b *Bundle) checkLife(add func(file string, err error)) {
	l, bad := &b.Life, func(format string, a ...any) { add("life.yml", fmt.Errorf(format, a...)) }
	if strings.Count(l.DeathText, "{cause}") != 1 {
		bad("death_text must contain one {cause} placeholder")
	}
	causes := slices.Concat(DeathCauseIDs[:], specialDeathCauses)
	for _, d := range l.Illness.Diseases {
		causes = append(causes, d.Cause) // an arc may end in a cause of its own (stroke, dementia…)
	}
	for _, id := range causes {
		if strings.TrimSpace(l.DeathCauses[id]) == "" {
			bad("death_causes missing text for %q", id)
		}
	}
	for id := range l.DeathCauses {
		if !slices.Contains(causes, id) {
			bad("death_causes has unknown cause %q", id)
		}
	}
	if l.StartSkill < 0 || l.StartSkill > 100 {
		bad("start_skill %d is outside [0,100]", l.StartSkill)
	}
	if l.HeatCooling < 0 {
		bad("heat_cooling must be >= 0")
	}
	b.checkAdaptation(l.Adaptation, bad)
	b.checkAgeing(bad)
	b.checkKin(&l.Figures.Kin, bad)
	b.checkFigureWork(l.Figures.Work, bad)
	for id, units := range l.NominalUnits2010 {
		if b.World.Territory(id) == nil || !positiveFinite(units) {
			bad("nominal_units_2010: invalid Territory or rate for %q", id)
		}
	}
	if l.Debt != nil {
		checkDebt(l.Debt, bad)
	}
	if h := l.Household; h.LeaveAge < 14 || h.LeaveAge > 25 || len(h.LeaveHomeGift) != 5 ||
		h.InheritShare < 0 || h.InheritShare > 1 || h.GiftText == "" || !strings.Contains(h.InheritText, "{name}") {
		bad("household: leave_age within [14,25], five leave_home_gift values, inherit_share within [0,1], gift_text and inherit_text with {name} are required")
	}
	for _, g := range l.Household.LeaveHomeGift {
		if !(g >= 0 && g < 1000) {
			bad("household: leave_home_gift values must be finite and >= 0")
		}
	}
	f := l.Figures
	if f.Max < 4 || f.Max > 40 {
		bad("figures: max must be within [4,40]")
	}
	if f.ChildChance < 0 || f.ChildChance > 1 || f.ChildChanceModern < 0 || f.ChildChanceModern > 1 || f.BetrayChance < 0 || f.BetrayChance > 1 ||
		f.YoungerSibling < 0 || f.YoungerSibling > 1 || f.YoungerSiblingModern < 0 || f.YoungerSiblingModern > 1 {
		bad("figures: chances must be within [0,1]")
	}
	if u := f.Unplanned; u != nil {
		if u.Event == "" || !(u.ChildfreeMult >= 0 && u.ChildfreeMult <= 1) || len(u.Rates) == 0 {
			bad("figures.unplanned needs an event, childfree_mult in [0,1] and rates")
		}
		for i, r := range u.Rates {
			if !(r.Chance >= 0 && r.Chance <= 0.5) || b.World.Territory(r.Territory) == nil ||
				i > 0 && u.Rates[i-1].Territory == r.Territory && u.Rates[i-1].From >= r.From {
				bad("figures.unplanned.rates[%d]: needs a known Territory, a chance in [0,0.5], rows of a Territory in rising from_year", i)
			}
		}
	}
	if f.ChildfreeFact != "" && b.Fact(f.ChildfreeFact) == nil {
		bad("figures: childfree_fact %q is not a declared fact", f.ChildfreeFact)
	}
	if f.Texts.Death == "" || f.Texts.Betrayal == "" || f.Texts.Child == "" || f.Texts.Meet == "" || l.Explain.Luck == "" {
		bad("figures.texts and explain.luck must not be empty")
	}
	seen := map[string]bool{}
	for _, d := range l.Deeds {
		if d == "" || seen[d] {
			bad("deeds: empty or duplicate id %q", d)
		}
		seen[d] = true
	}
}

func validStat(s string) bool { return slices.Contains(Stats, s) }

// decode parses YAML strictly: unknown keys are errors.
func decode(raw []byte, out any) error {
	if cache := parsedCache.Load(); cache != nil {
		return decodeCached(cache, raw, out)
	}
	return decodeStrict(raw, out)
}

func decodeStrict(raw []byte, out any) error {
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		return err
	}
	return nil
}

// parsedCache, when set, keeps the parsed YAML of every file that decoded cleanly, by the hash of its bytes
// and the target type. Parsing is most of the cost of a Load, and a process that loads the same files again and
// again (the test suites: every test builds its own sandbox of the shipped content) then parses each file once
// and only converts the parsed tree into fresh values afterwards. Off by default: a server loads once and
// should not keep the trees.
var parsedCache atomic.Pointer[sync.Map]

// ShareParsedYAML turns the parsed-YAML cache on for the rest of the process (see parsedCache). The decoded
// values are fresh on every Load; only the parse is shared, so loaded bundles never share state.
func ShareParsedYAML() { parsedCache.CompareAndSwap(nil, new(sync.Map)) }

type parsedKey struct {
	sum [sha256.Size]byte
	typ reflect.Type
}

type parsedEntry struct {
	once sync.Once
	node yaml.Node
	ok   bool
}

// decodeCached decodes like decodeStrict. The first decode of some bytes into some type runs strictly (unknown
// keys are errors) and, when it succeeds, parses the bytes once more to keep the tree; later decodes convert
// that tree (the bytes already passed the strict check for this type). A failure is never cached, so its error
// is the one the strict decode reports.
func decodeCached(cache *sync.Map, raw []byte, out any) error {
	key := parsedKey{sha256.Sum256(raw), reflect.TypeOf(out)}
	v, _ := cache.LoadOrStore(key, &parsedEntry{})
	e := v.(*parsedEntry)
	var first error
	ran := false
	e.once.Do(func() {
		ran = true
		if first = decodeStrict(raw, out); first != nil {
			return
		}
		e.ok = yaml.Unmarshal(raw, &e.node) == nil
	})
	if ran {
		return first
	}
	if !e.ok || e.node.Kind == 0 {
		return decodeStrict(raw, out)
	}
	return e.node.Decode(out)
}

// decodeFiles decodes the named files into one T each, in parallel (YAML decoding is most of the cost of
// Load and the files are independent). Results and errors are in the order of names.
func decodeFiles[T any](files map[string][]byte, names []string) ([]T, []error) {
	out := make([]T, len(names))
	errs := make([]error, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = decode(files[name], &out[i])
		}()
	}
	wg.Wait()
	return out, errs
}

func collect(fsys fs.FS) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || (path.Ext(p) != ".yml" && path.Ext(p) != ".yaml") {
			return nil
		}
		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		files[p] = raw
		return nil
	})
	return files, err
}

// Hash the diorama comment edits as their original lines so saved Lives can replay.
// Match only those exact comments. Scene vocabulary data still participates in the hash.
var legacySceneComments = strings.NewReplacer(
	"\n# The vocabulary of scene descriptors for the pixel-art diorama. Cards may carry `scene: [market, night, fire]`;\n",
	"\n# The vocabulary of scene descriptors (phase 8a, shadow-puppet stage 8a+). Cards may carry `scene: [market, night, fire]`;\n",
	"\n# The costumes the web sprite atlas draws. A name must be listed here to be used in `settings`.\n",
	"\n# The dress puppets wear, by name; the web atlas draws each one. A name must be listed here to be used in `settings`.\n",
	"\n# Prop tags that, when a card carries them, are drawn as the focus of the diorama\n",
	"\n# Prop tags that, when a card carries them, are staged as the focal puppet or prop at the centre of the screen\n",
	"\n# The focus of an interlude: Judgment shows the judge's throne.\n",
	"\n# The focal of a stage that is not a card: Judgment is staged on the judge's throne.\n",
)

func version(files map[string][]byte) string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	// Normalising a file is pure and independent of the others, so it runs in parallel; the hash itself is
	// still fed in sorted-name order.
	prepared := make([][]byte, len(names))
	skip := make([]bool, len(names))
	var wg sync.WaitGroup
	for i, n := range names {
		if strings.HasPrefix(n, "reviews/") {
			skip[i] = true // review data does not change what a Life plays
			continue
		}
		if strings.HasPrefix(n, "briefs/") { // only a brief's natives change what a Life plays (ADR 0007 addendum)
			var keep []byte
			for line := range bytes.Lines(files[n]) {
				if bytes.HasPrefix(line, []byte("natives:")) {
					keep = append(keep, bytes.TrimRight(line, "\r\n")...)
					keep = append(keep, '\n')
				}
			}
			prepared[i], skip[i] = keep, len(keep) == 0
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			raw := bytes.ReplaceAll(files[n], []byte("\r\n"), []byte("\n"))
			if n == "scene_vocab.yml" {
				raw = []byte(legacySceneComments.Replace(string(raw)))
			}
			raw = stripReviewLines(raw)
			if strings.HasPrefix(n, "moments/") {
				raw = stripInlineReviewState(raw)
			}
			prepared[i] = raw
		}()
	}
	wg.Wait()
	h := sha256.New()
	for i, n := range names {
		if skip[i] {
			continue
		}
		h.Write([]byte(n))
		h.Write([]byte{0})
		h.Write(prepared[i])
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}
