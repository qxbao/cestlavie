package content

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// Afterlife limits fixed by the design (Afterlife; Cycle & meta).
const (
	StatMemory      = "memory" // the shared past-life memory stat, present in every Cosmology
	MaxImprints     = 5        // a Soul holds at most this many Imprints (ADR 0030; 3 before)
	MaxImprintLives = 3        // an Imprint lasts 1–3 Lives
	MinGateOptions  = 2        // a chosen Rebirth Gate offers 2–3 options
	MaxGateOptions  = 3
)

// The rarities of an Imprint (ADR 0033), easiest first: the harder an Imprint is to get, the stronger it may be.
const (
	RarityCommon    = "common"
	RarityRare      = "rare"
	RarityLegendary = "legendary"
)

// ImprintRarities lists the rarities, easiest first.
var ImprintRarities = []string{RarityCommon, RarityRare, RarityLegendary}

// ImprintCap is the most an Imprint of a rarity may do, each as an absolute value: Skill growth per Skill, Heat,
// mortality and income in percent; Yearly the sum of its yearly stat points; Start each birth stat; Skills each
// birth Skill; Money the birth money; Weights each card weight; Lives how many Lives it lasts.
type ImprintCap struct {
	Growth, Heat, Mortality, Income, Yearly, Start, Skills, Weights, Lives int
	Money                                                                  float64
}

// ImprintCaps are the effect budgets of each rarity (decided with the user 2026-12-01): a common Imprint passes
// lightly, a legendary one may reshape a Life.
var ImprintCaps = map[string]ImprintCap{
	RarityCommon:    {Growth: 25, Heat: 25, Mortality: 10, Income: 10, Yearly: 0, Start: 8, Skills: 5, Weights: 60, Lives: 1, Money: 0.5},
	RarityRare:      {Growth: 60, Heat: 50, Mortality: 25, Income: 30, Yearly: 1, Start: 15, Skills: 10, Weights: 150, Lives: 2, Money: 1},
	RarityLegendary: {Growth: 150, Heat: 100, Mortality: 50, Income: 80, Yearly: 3, Start: 40, Skills: 20, Weights: 300, Lives: 3, Money: 3},
}

// SummitKeys are the fixed keys of the `summit` map (ADR 0033); an Occupation id is the other kind of key.
var SummitKeys = []string{TrackPolitics, TrackArmy, WayCoup, "billion"}

// ImprintKinds are the moods of an Imprint: some are negative and some mixed.
var ImprintKinds = []string{"positive", "negative", "mixed"}

// AfterStat is a Cosmology-specific stat (0–100).
type AfterStat struct {
	ID    string `yaml:"id"`
	Name  string `yaml:"name"`
	Start int    `yaml:"start"`
}

// Cosmology is a model of the Afterlife: its stats, its Realms (see Realm) and how its Faiths judge a Life.
type Cosmology struct {
	ID    string      `yaml:"id"`
	Name  string      `yaml:"name"`
	Stats []AfterStat `yaml:"stats"`
	// Vital is the stat whose fall to 0 is the second death.
	Vital string `yaml:"vital"`
	// DepthStat (optional) is a Cosmology stat that always mirrors the Depth of the Soul's Realm (0 in an
	// unlayered Realm), so events and conditions can read how deep the Soul is.
	DepthStat string `yaml:"depth_stat"`
	// SecondDeathText is shown when it happens; SecondDeathImprint (a negative Imprint) is what it costs.
	SecondDeathText string `yaml:"second_death_text"`
	// GateText is the line of the year the Rebirth Gate opens.
	GateText           string `yaml:"gate_text"`
	SecondDeathImprint string `yaml:"second_death_imprint"`
	// Grades (optional) sum an Afterlife up as an Afterlife Record when its Gate opens (ADR 0022): `high` and `middle`
	// are conditions over the Soul at that moment (soul.*, realm, year, role, peak); a Soul that meets neither is low.
	// Without them a chosen Gate is middle. A forced Gate is always low.
	Grades GateGrades `yaml:"grades"`
	// Potion (optional) is the scene at a chosen Rebirth Gate where the Soul decides whether to keep its
	// past-life memory (Meng Po's soup in the Underworld – Six Paths).
	Potion *Potion            `yaml:"potion"`
	Money  *AfterlifeCurrency `yaml:"-"`
	// shared holds the display names of the stats every Cosmology has (memory, Veneration), set at load.
	shared map[string]string
}

// PotionChoice is one answer to the Potion scene.
type PotionChoice struct {
	Label string `yaml:"label"`
	Text  string `yaml:"text"` // the outcome line
}

// Potion is the memory choice at a Rebirth Gate. Drinking wipes the shared past-life memory (the default
// outcome of every rebirth); refusing keeps it, at the cost of the Refuse Imprint, and gives the next Life
// at least Refuse.Memory of it, which is what makes a memory Anomaly possible there.
type Potion struct {
	Title  string        `yaml:"title"`
	Text   string        `yaml:"text"`
	Drink  PotionChoice  `yaml:"drink"`
	Refuse PotionRefusal `yaml:"refuse"`
}

// PotionRefusal is the answer that keeps the memory.
type PotionRefusal struct {
	PotionChoice `yaml:",inline"`
	// Imprint is the cost of refusing (an Imprint id).
	Imprint string `yaml:"imprint"`
	// Memory is the least memory a refusing Soul carries into its next Life (0–100).
	Memory int `yaml:"memory"`
}

// JudgmentRule is one declarative rule of a Faith: the first rule whose condition holds sends the Soul to Realm.
type JudgmentRule struct {
	When  string `yaml:"when"` // expr over JudgmentEnv; empty = always (the last rule must be so)
	Realm string `yaml:"realm"`
	Text  string `yaml:"text"` // the qualitative Judgment scene; never a number

	program *vm.Program
}

// Judgment is the rule set of one or more Faiths of a Cosmology.
type Judgment struct {
	Cosmology string   `yaml:"cosmology"`
	Faiths    []string `yaml:"faiths"`
	// Branches (optional) limits the rule set to these denominations of its Faiths; a rule set without
	// Branches judges every branch no other rule set claims.
	Branches []string       `yaml:"branches"`
	Rules    []JudgmentRule `yaml:"rules"`
}

// JudgmentEnv gives Faith rules the neutral Deed log and facts about the Life and its death (ADR 0002).
type JudgmentEnv struct {
	Faith      string         `expr:"faith"`
	Branch     string         `expr:"branch"` // the denomination within the Faith ("" if it has none)
	Devotion   int            `expr:"devotion"`
	Deeds      map[string]int `expr:"deeds"` // count by Deed kind
	Age        int            `expr:"age"`
	DeathCause string         `expr:"death_cause"` // empty when there was no mortal death
	// Facts are the ended Life's facts as cards read them (`facts.wrongly_convicted`): a court's wrong verdict can
	// send the dead to the City of the Wrongly Dead. Empty for a Judgment outside a Life (Judge).
	Facts map[string]any `expr:"facts"`
	// Remembered: a spouse or child of the ended Life still lives to keep its altar (false outside a Life), so a
	// verdict does not say "no one keeps an altar for you" to a Soul with heirs (2026-12-01 playtest).
	Remembered bool `expr:"remembered"`
	// Realm is the Realm Judgment chose; only Role entry conditions see it.
	Realm string `expr:"realm"`
}

// RealmPursuit is a Realm-specific Pursuit. It grows Cosmology stats every year, earns and meets Figures; it never
// moves the Soul, opens the Rebirth Gate or Abides (ADR 0022: the Afterlife does that by Sentences and Offers).
type RealmPursuit struct {
	ID      string         `yaml:"id"`
	Name    string         `yaml:"name"`
	When    string         `yaml:"when"` // expr over Env (Soul stats, Realm…)
	Default bool           `yaml:"default"`
	Paid    bool           `yaml:"paid"`   // earns the Cosmology's Pursuit pay when practiced
	Growth  map[string]int `yaml:"growth"` // Cosmology stat deltas per year
	Meets   []Meet         `yaml:"meets"`  // inhabitants and factions met, as Figures
	// Summary and Locked are optional player-facing overrides; without them the picker derives the line from
	// the Pursuit's growth and `when` (ui-design §10).
	Summary string `yaml:"summary"`
	Locked  string `yaml:"locked"`

	program *vm.Program
}

// Kinds of a Realm move (ADR 0022).
const (
	MoveSentence = "sentence" // the Soul is moved at once when the condition holds
	MoveOffer    = "offer"    // the Soul is asked and may decline; the Offer comes again `every` years
)

// Offer defaults (ADR 0022).
const (
	DefaultOfferEvery      = 10 // years between two asks of a declined Offer
	DefaultRebirthAfter    = 5  // the first rebirth Offer comes no earlier than this Afterlife year
	DefaultRebirthRefusals = 5  // declined rebirth Offers before the Gate is forced
)

// Move is a way the Afterlife moves a Soul from a Realm to another of the same Cosmology: a Sentence or an Offer.
// A rank's Offers (Rank.Offers) have the same shape and are always Offers.
type Move struct {
	To    string `yaml:"to"`
	Kind  string `yaml:"kind"`
	When  string `yaml:"when"`  // expr over Env; a Sentence needs one, an Offer without one is always made
	Every int    `yaml:"every"` // Offers: years between two asks (0 = DefaultOfferEvery)
	After int    `yaml:"after"` // Offers: years the Soul spends in the Realm before the first ask (0 = at once)
	// Text is the line of a Sentence, or the text of an Offer's card; Label the accept button of an Offer.
	Text  string `yaml:"text"`
	Label string `yaml:"label"`

	program *vm.Program
}

// Holds reports whether the move's condition holds in env (always, without one).
func (m *Move) Holds(env Env) bool { return whenHolds(m.program, env) }

// Interval is the years between two asks of the Offer.
func (m *Move) Interval() int { return cmpOr(m.Every, DefaultOfferEvery) }

// RebirthOffer says when a Realm offers the Soul rebirth: once When holds, no earlier than After Afterlife years,
// then every Every years; after Refusals declines the Gate is forced.
type RebirthOffer struct {
	When     string `yaml:"when"`
	After    int    `yaml:"after"`
	Every    int    `yaml:"every"`
	Refusals int    `yaml:"refusals"`

	program *vm.Program
}

// Holds reports whether the Realm offers rebirth in env (its `when`; the year rules are the engine's).
func (r *RebirthOffer) Holds(env Env) bool { return whenHolds(r.program, env) }

// Start is the first Afterlife year the Offer may come.
func (r *RebirthOffer) Start() int { return cmpOr(r.After, DefaultRebirthAfter) }

// Interval is the years between two asks.
func (r *RebirthOffer) Interval() int { return cmpOr(r.Every, DefaultOfferEvery) }

// Limit is the declines before the Gate is forced.
func (r *RebirthOffer) Limit() int { return cmpOr(r.Refusals, DefaultRebirthRefusals) }

// AbideOffer is the Offer to leave the Cycle for good from a Realm (the Pure Land) or a reigning throne.
type AbideOffer struct {
	When  string `yaml:"when"`
	Every int    `yaml:"every"`
	After int    `yaml:"after"` // years the Soul spends in its current Realm before the first ask (0 = at once)
	Label string `yaml:"label"` // the accept button

	program *vm.Program
}

// Holds reports whether the Offer to Abide is made in env.
func (o *AbideOffer) Holds(env Env) bool { return whenHolds(o.program, env) }

// Interval is the years between two asks.
func (o *AbideOffer) Interval() int { return cmpOr(o.Every, DefaultOfferEvery) }

// whenHolds runs a compiled `when`; a missing one always holds.
func whenHolds(p *vm.Program, env Env) bool {
	if p == nil {
		return true
	}
	out, err := expr.Run(p, env)
	ok, _ := out.(bool)
	return err == nil && ok
}

func cmpOr(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

// compileWhen compiles a `when` over Env; an empty one is nil (always holds).
func compileWhen(when string, bad func(string, ...any)) *vm.Program {
	if when == "" {
		return nil
	}
	prog, err := compileCond(when)
	if err != nil {
		bad("when expression %q is invalid: %v", when, err)
	}
	return prog
}

// Grades of an Afterlife Record, lowest first, and how many options a Gate of each grade offers.
var (
	Grades       = []string{"low", "middle", "high"}
	GradeOptions = map[string]int{"low": 1, "middle": 2, "high": 3}
)

// GateGrades are the conditions of a Cosmology's two upper grades.
type GateGrades struct {
	High   string `yaml:"high"`
	Middle string `yaml:"middle"`

	high, middle *vm.Program
}

// Of grades the Soul in env: high, middle or low; middle without conditions.
func (g *GateGrades) Of(env Env) string {
	switch {
	case g.High == "" && g.Middle == "":
		return "middle"
	case g.high != nil && whenHolds(g.high, env):
		return "high"
	case g.middle != nil && whenHolds(g.middle, env):
		return "middle"
	}
	return "low"
}

// GradeRank orders the grades (low 0, middle 1, high 2; an empty grade is low).
func GradeRank(g string) int { return max(0, slices.Index(Grades, g)) }

// GateOption is one concrete rebirth option of a Rebirth Gate.
type GateOption struct {
	ID       string `yaml:"id"`
	Label    string `yaml:"label"`
	CostText string `yaml:"cost_text"` // the stated cost, shown with the option
	// When makes the option a "better" one, offered only to a better Afterlife; empty = always offered.
	When string `yaml:"when"`
	// Years is the inclusive era the rebirth year is drawn from; Territories the ones the Territory is
	// drawn from (empty = by the real births of the drawn year).
	Years       [2]int   `yaml:"years"`
	Territories []string `yaml:"territories"`
	// Start (Life stat deltas) and Imprint are the cost the next Life carries.
	Start   Effects `yaml:"start"`
	Imprint string  `yaml:"imprint"`
	// IncomeFifth (1–5, 0 = drawn) is the income fifth the family is born in, so an option that names a poor or a
	// rich house keeps its word (2026-12-01 playtest: "a poor village" was born into a well-off family).
	IncomeFifth int `yaml:"income_fifth"`
	// Grade is the lowest Afterlife Record grade the option is offered to (low when empty).
	Grade string `yaml:"grade"`
	// The start of the next Life (ADR 0022): its Birth Standing (where the Territory-year has it), Temperament, Gifts
	// added to the drawn ones, and Skill changes.
	Standing    string         `yaml:"standing"`
	Temperament string         `yaml:"temperament"`
	Gifts       []string       `yaml:"gifts"`
	Skills      map[string]int `yaml:"skills"`
	// Residence, if set ("rural" or "urban"), is where in the Territory the next Life is born: "a village with an
	// old temple" is not a city (playtest 2026-12-01).
	Residence string `yaml:"residence"`
	// ParentWork, if set, is the Occupation the father takes as his first job when it is open to him: "a military
	// family" is not a family of farmers (2026-12-02 playtest).
	ParentWork string `yaml:"parent_work"`

	program *vm.Program
}

// Realm is a place of a Cosmology; the Afterlife runs in one Realm at a time.
type Realm struct {
	ID        string         `yaml:"id"`
	Cosmology string         `yaml:"cosmology"`
	Name      string         `yaml:"name"`
	Text      string         `yaml:"text"` // shown on arrival
	Pursuits  []RealmPursuit `yaml:"pursuits"`
	Gate      []GateOption   `yaml:"gate_options"`
	// Imprint (optional) is the mark the Realm leaves on a Soul that is reborn from it.
	Imprint string `yaml:"imprint"`
	// Sustained (optional): the Realm feeds its Souls, so a Soul with no one left to make offerings does not starve
	// there (2026-12-01 playtest: a monk in the Pure Land was told the soul "began to wither" in year one).
	Sustained bool `yaml:"sustained"`
	// Depth (optional) is the level of the Realm in its Cosmology, e.g. 1–18 of the hell levels; 0 = not layered.
	Depth int `yaml:"depth"`
	// Moves are the Sentences and Offers that take the Soul to other Realms of the Cosmology, checked every year.
	Moves []Move `yaml:"moves"`
	// Rebirth says when the Realm offers rebirth.
	Rebirth RebirthOffer `yaml:"rebirth"`
	// Abide (optional) is the Offer to leave the Cycle from this Realm; AbideText is shown when it is accepted.
	Abide     *AbideOffer `yaml:"abide"`
	AbideText string      `yaml:"abide_text"`
}

// Imprint is what an Afterlife leaves on a Soul: it lasts Lives Lives, then fades.
type Imprint struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
	Text string `yaml:"text"`
	Kind string `yaml:"kind"`
	// Rarity (common, rare or legendary) is how hard the Imprint is to get; it caps how strong its effects may be
	// (ImprintCaps, ADR 0033).
	Rarity string  `yaml:"rarity"`
	Lives  int     `yaml:"lives"`
	Start  Effects `yaml:"start"` // Life effects at birth
	// Skills are Skill deltas at birth.
	Skills map[string]int `yaml:"skills"`
	// WipeMemory empties the shared past-life memory stat when the Imprint is gained.
	WipeMemory bool `yaml:"wipe_memory"`
	// Hint says how the Imprint is gained (shown in the Imprint Book before the account has met it). Pickable (true
	// when absent) lets a new Soul start with it once the account has met it (ADR 0022).
	Hint     string `yaml:"hint"`
	Pickable *bool  `yaml:"pickable"`
	// Lasting effects through the whole Life (ADR 0022): Skill growth in percent, Heat gained in percent, the
	// mortality hazard in percent, and the Temperament and Gifts the Life is born with. Cards read `imprint.<id>`.
	SkillGrowth map[string]int `yaml:"skill_growth"`
	Heat        int            `yaml:"heat"`
	Mortality   int            `yaml:"mortality"`
	Temperament string         `yaml:"temperament"`
	Gifts       []string       `yaml:"gifts"`
	// CardWeights scales the draw weight of cards in percent while the Life carries the Imprint: `anomaly` (the
	// Anomaly cards), `pursuit:<id>` (the cards of a Pursuit) or `scene:<tag>` (cards with a scene tag).
	CardWeights map[string]int `yaml:"card_weights"`
	// GateOptions are Rebirth Gate options the Imprint opens at any Gate while the Soul holds it.
	GateOptions []GateOption `yaml:"gate_options"`
	// Income adds percent to the Life's own yearly income; Yearly adds stat points every year of the Life (ADR 0030).
	Income int            `yaml:"income"`
	Yearly map[string]int `yaml:"yearly"`
	// Earn (optional) is a condition read on the Life's env when it ends (with death_age and death_cause filled, as in
	// the Afterlife): a Life it holds for earns the Imprint, which
	// acts from the next Life on (ADR 0030). A Life card may also earn it with the outcome hook `imprint: <id>`.
	Earn string `yaml:"earn"`
	// Lines are the Hidden lines the Imprint opens in a Life (chains of Life cards); Quests its Afterlife quest lines,
	// offered to a Soul that holds it (ADR 0030).
	Lines  []ImprintLine `yaml:"lines"`
	Quests []Quest       `yaml:"quests"`

	earn *vm.Program
}

// ImprintLine is a Hidden line of a Life: Cards are the ids of its Life cards, first to last. It opens when its
// first card is met and is finished when its last one is (ADR 0030).
type ImprintLine struct {
	ID    string   `yaml:"id"`
	Name  string   `yaml:"name"`
	Hint  string   `yaml:"hint"`
	Cards []string `yaml:"cards"`
}

// Earned reports whether a Life that ends with env earns the Imprint through its `earn` condition.
func (i *Imprint) Earned(env Env) bool { return i.earn != nil && holds(i.earn, env) }

// LineKey is the id under which the Imprint Book remembers a Hidden line (a Life line or an Afterlife quest).
func LineKey(imprint, line string) string { return "line:" + imprint + ":" + line }

// LineKeys lists the Imprint's Hidden lines as LineKey ids with their names, Life lines first.
func (i *Imprint) LineKeys() (keys, names []string) {
	for _, l := range i.Lines {
		keys, names = append(keys, LineKey(i.ID, l.ID)), append(names, l.Name)
	}
	for _, q := range i.Quests {
		keys, names = append(keys, LineKey(i.ID, q.ID)), append(names, q.Name)
	}
	return keys, names
}

// CardWeight is the factor the Imprint applies to the draw weight of a card (1 when none of its keys match).
func (i *Imprint) CardWeight(eventID string, pursuits, scene []string) float64 {
	w := 1.0
	for _, k := range sortedPercentKeys(i.CardWeights) {
		kind, v, _ := strings.Cut(k, ":")
		match := kind == "anomaly" && strings.HasPrefix(eventID, "anomaly_") ||
			kind == "pursuit" && slices.Contains(pursuits, v) || kind == "scene" && slices.Contains(scene, v)
		if match {
			w *= max(0, 1+float64(i.CardWeights[k])/100)
		}
	}
	return w
}

func sortedPercentKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// CanPick reports whether a new Soul may start with the Imprint.
func (i *Imprint) CanPick() bool { return i.Pickable == nil || *i.Pickable }

// MemoryStat names the shared past-life memory stat.
type MemoryStat struct {
	Name string `yaml:"name"`
}

// Texts are the player-facing lines of the scenes between the stages of a Soul's cycle.
type Texts struct {
	JudgmentTitle    string `yaml:"judgment_title"`
	JudgmentContinue string `yaml:"judgment_continue"` // label of the button that leaves the scene
	// RankDown opens the line of a demotion ("%s" is the lower rank's name), before that rank's own description.
	RankDown         string `yaml:"rank_down"`
	DissolutionTitle string `yaml:"dissolution_title"`
	Dissolution      string `yaml:"dissolution"`
	GateTitle        string `yaml:"gate_title"`
	GateText         string `yaml:"gate_text"`
	GateStay         string `yaml:"gate_stay"` // label of the choice to stay in the Realm (a declined rebirth Offer)
	// The Offers (ADR 0022): the rebirth Offer's card, its accept button, the decline button of every Offer, the
	// line of a Gate forced after too many declines, the title of an Offer to Abide, and the card of the way back
	// from a Role's errand ("%s" is the Role's Realm).
	RebirthTitle  string `yaml:"rebirth_title"`
	RebirthText   string `yaml:"rebirth_text"`
	RebirthAccept string `yaml:"rebirth_accept"`
	OfferDecline  string `yaml:"offer_decline"`
	OfferDeclined string `yaml:"offer_declined"` // the line of a declined Offer
	RebirthForced string `yaml:"rebirth_forced"`
	RebirthCount  string `yaml:"rebirth_count"` // added to the rebirth Offer once declined: "%d" declines so far, "%d" the limit
	// RebirthFinal (optional) replaces RebirthCount on the last Offer a Soul may still decline.
	RebirthFinal string `yaml:"rebirth_final"`
	// RebirthWait is the line under "stay" on a rebirth Offer ("%d" years to the next one); RebirthLast replaces it
	// when the End of the Three Worlds comes first. Both optional.
	RebirthWait string `yaml:"rebirth_wait"`
	RebirthLast string `yaml:"rebirth_last"`
	AbideTitle  string `yaml:"abide_title"`
	// AbideAsk (optional) is the question of an abiding Offer; the Realm's or throne's abide text, which tells the
	// ending, comes only once it is accepted (2026-12-01 playtest: the Offer said "you have left the cycle" before
	// the choice).
	AbideAsk string `yaml:"abide_ask"`
	// AbideDecline (optional) replaces OfferDecline on an Offer to Abide, whose own label often says "stay" too
	// (2026-12-07 playtest: "Ở lại" beside "Ở lại dưới bóng cây", the two meaning opposite things).
	AbideDecline string `yaml:"abide_decline"`
	ReturnText   string `yaml:"return_text"`
	ReturnLabel  string `yaml:"return_label"`
	ImprintTitle string `yaml:"imprint_title"`
	ImprintText  string `yaml:"imprint_text"` // the drop-one choice when a fourth Imprint arrives
}

// Afterlife is all Afterlife content.
type Afterlife struct {
	Texts       Texts
	Memory      MemoryStat
	Cosmologies []*Cosmology
	Realms      []*Realm
	Imprints    []*Imprint
	Judgments   []*Judgment
	Roles       []*Role
	EndOfWorlds EndOfWorlds
	Cycle       Cycle
}

// afterFile is the shape of one content/afterlife/*.yml file; every key is optional.
type afterFile struct {
	Texts       *Texts              `yaml:"texts"`
	Memory      *MemoryStat         `yaml:"memory"`
	Cosmologies []*Cosmology        `yaml:"cosmologies"`
	Realms      []*Realm            `yaml:"realms"`
	Imprints    []*Imprint          `yaml:"imprints"`
	Judgment    []*Judgment         `yaml:"judgment"`
	Roles       []*Role             `yaml:"roles"`
	EndOfWorlds *EndOfWorlds        `yaml:"end_of_worlds"`
	Cycle       *Cycle              `yaml:"cycle"`
	Money       []AfterlifeCurrency `yaml:"money"`
}

// Cosmology looks a Cosmology up by id (nil if unknown).
func (a *Afterlife) Cosmology(id string) *Cosmology {
	for _, c := range a.Cosmologies {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// Realm looks a Realm up by id (nil if unknown).
func (a *Afterlife) Realm(id string) *Realm {
	for _, r := range a.Realms {
		if r.ID == id {
			return r
		}
	}
	return nil
}

// checkImprintLines checks that every card of an Imprint's Hidden lines is a Life event (run after the events load).
func (b *Bundle) checkImprintLines(add func(file string, err error)) {
	for _, i := range b.Afterlife.Imprints {
		for _, l := range i.Lines {
			for _, id := range l.Cards {
				if e := b.Event(id); e == nil || len(e.Realms) > 0 {
					add("afterlife/", fmt.Errorf("imprint %q: line %q: %q is not a Life event", i.ID, l.ID, id))
				}
			}
		}
		for _, m := range summitRef.FindAllStringSubmatch(i.Earn, -1) { // after the Occupations are loaded
			if !slices.Contains(SummitKeys, m[1]) && len(b.Occupations) > 0 && b.Occupation(m[1]) == nil { // a catalogue without Occupations cannot say
				add("afterlife/", fmt.Errorf("imprint %q: earn reads summit.%s, which is neither %v nor an Occupation", i.ID, m[1], SummitKeys))
			}
		}
	}
}

// anyStat says whether s is the shared memory stat or a stat of some Cosmology (an Imprint's quest may run in any).
func (a *Afterlife) anyStat(s string) bool {
	return s == StatMemory || slices.ContainsFunc(a.Cosmologies, func(c *Cosmology) bool { return slices.Contains(c.StatIDs(), s) })
}

// Imprint looks an Imprint up by id (nil if unknown).
func (a *Afterlife) Imprint(id string) *Imprint {
	for _, i := range a.Imprints {
		if i.ID == id {
			return i
		}
	}
	return nil
}

// JudgmentFor returns the rule set for the whole Faith, the one that names no branch (nil if none does).
func (a *Afterlife) JudgmentFor(faith string) *Judgment { return a.JudgmentForBranch(faith, "") }

// JudgmentForBranch returns the rule set that judges a Life of faith and branch: the one that names the branch,
// otherwise the one for the whole Faith (nil if none does).
func (a *Afterlife) JudgmentForBranch(faith, branch string) *Judgment {
	var whole *Judgment
	for _, j := range a.Judgments {
		if !slices.Contains(j.Faiths, faith) {
			continue
		}
		if len(j.Branches) == 0 {
			whole = j
		} else if branch != "" && slices.Contains(j.Branches, branch) {
			return j
		}
	}
	return whole
}

// StatIDs lists the stat ids of a Cosmology, the shared memory stat included.
func (c *Cosmology) StatIDs() []string {
	ids := []string{StatMemory}
	for _, s := range c.Stats {
		ids = append(ids, s.ID)
	}
	return ids
}

// Decide returns the first rule that holds for env. The last rule has no condition (checked at load),
// so there is always one; a condition that fails to evaluate counts as not holding.
func (j *Judgment) Decide(env JudgmentEnv) *JudgmentRule {
	for i := range j.Rules {
		r := &j.Rules[i]
		if r.program == nil {
			return r
		}
		if out, err := expr.Run(r.program, env); err == nil {
			if ok, _ := out.(bool); ok {
				return r
			}
		}
	}
	return &j.Rules[len(j.Rules)-1]
}

// Pursuit looks a Realm Pursuit up by id (nil if unknown).
func (r *Realm) Pursuit(id string) *RealmPursuit {
	for i := range r.Pursuits {
		if r.Pursuits[i].ID == id {
			return &r.Pursuits[i]
		}
	}
	return nil
}

// DefaultPursuit is the Realm Pursuit a Soul starts in.
func (r *Realm) DefaultPursuit() *RealmPursuit {
	for i := range r.Pursuits {
		if r.Pursuits[i].Default {
			return &r.Pursuits[i]
		}
	}
	return nil
}

// Available reports whether the Realm Pursuit can be taken in env.
func (p *RealmPursuit) Available(env Env) bool {
	if p.program == nil {
		return true
	}
	out, err := expr.Run(p.program, env)
	ok, _ := out.(bool)
	return err == nil && ok
}

// Eligible reports whether the option is offered in env.
func (o *GateOption) Eligible(env Env) bool {
	if o.program == nil {
		return true
	}
	out, err := expr.Run(o.program, env)
	ok, _ := out.(bool)
	return err == nil && ok
}

func (b *Bundle) loadAfterlife(files map[string][]byte, add func(file string, err error)) {
	a := &Afterlife{}
	b.Afterlife = a
	var names []string
	for name := range files {
		if strings.HasPrefix(name, "afterlife/") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		add("afterlife/", errors.New("no Afterlife content"))
		return
	}
	file := map[any]string{} // where each item came from, for error messages
	var currencies []*AfterlifeCurrency
	hasMemory, hasTexts, hasEnd, hasCycle := false, false, false, false
	for _, name := range names {
		var f afterFile
		if err := decode(files[name], &f); err != nil {
			add(name, err)
			continue
		}
		if f.Texts != nil {
			a.Texts, hasTexts = *f.Texts, true
		}
		if f.Memory != nil {
			a.Memory, hasMemory = *f.Memory, true
		}
		for _, c := range f.Cosmologies {
			a.Cosmologies, file[c] = append(a.Cosmologies, c), name
		}
		for i := range f.Money {
			m := &f.Money[i]
			currencies, file[m] = append(currencies, m), name
		}
		for _, r := range f.Realms {
			a.Realms, file[r] = append(a.Realms, r), name
		}
		for _, i := range f.Imprints {
			a.Imprints, file[i] = append(a.Imprints, i), name
		}
		for _, j := range f.Judgment {
			a.Judgments, file[j] = append(a.Judgments, j), name
		}
		for _, r := range f.Roles {
			a.Roles, file[r] = append(a.Roles, r), name
		}
		if f.Cycle != nil {
			a.Cycle, hasCycle = *f.Cycle, true
		}
		if f.EndOfWorlds != nil {
			a.EndOfWorlds, hasEnd = *f.EndOfWorlds, true
		}
	}
	if !hasMemory || a.Memory.Name == "" {
		add("afterlife/", errors.New("memory.name is required (the shared past-life memory stat)"))
	}
	if t := a.Texts; !hasTexts || slices.Contains([]string{t.JudgmentTitle, t.JudgmentContinue, t.DissolutionTitle,
		t.Dissolution, t.GateTitle, t.GateText, t.GateStay, t.ImprintTitle, t.ImprintText, t.RebirthTitle, t.RebirthText,
		t.RebirthAccept, t.OfferDecline, t.OfferDeclined, t.RebirthForced, t.RebirthCount, t.AbideTitle, t.ReturnText, t.ReturnLabel}, "") {
		add("afterlife/", errors.New("texts: every scene text must be given"))
	}
	for _, i := range a.Imprints {
		b.checkImprint(a, i, func(err error) { add(file[i], err) })
	}
	for _, c := range a.Cosmologies {
		b.checkCosmology(a, c, func(err error) { add(file[c], err) })
	}
	for _, r := range a.Realms {
		b.checkRealm(a, r, func(err error) { add(file[r], err) })
	}
	for _, m := range currencies {
		b.checkMoney(a, m, func(err error) { add(file[m], err) })
	}
	if e := a.EndOfWorlds; !hasEnd || slices.Contains([]string{e.Title, e.LifeText, e.AfterlifeText, e.SceneText, e.Cross.Label, e.Cross.Text, e.Abide.Label, e.Abide.Text}, "") {
		add("afterlife/", errors.New("end_of_worlds: title, life_text, afterlife_text, scene_text, cross and abide must be given"))
	} else if e.Memory < 0 || e.Memory > 100 {
		add("afterlife/", errors.New("end_of_worlds: memory must be within [0,100]"))
	} else if a.Imprint(e.Imprint) == nil {
		add("afterlife/", fmt.Errorf("end_of_worlds: broken reference imprint=%q", e.Imprint))
	}
	if !hasCycle {
		add("afterlife/", errors.New("cycle: the Veneration, lineage, watching and rebirth content must be given"))
	} else {
		b.checkCycle(a, func(err error) { add("afterlife/", err) })
	}
	for _, c := range a.Cosmologies {
		c.shared = map[string]string{StatMemory: a.Memory.Name, StatVeneration: a.Cycle.Veneration.Name}
	}
	for _, r := range a.Roles {
		b.checkRole(a, r, func(err error) { add(file[r], err) })
	}
	covered := map[string]bool{}
	for _, j := range a.Judgments {
		b.checkJudgment(a, j, covered, func(err error) { add(file[j], err) })
	}
	if len(a.Judgments) > 0 { // a Faith nobody judges would leave a Life without a Realm
		for _, f := range FaithIDs {
			if f != "none" && !covered[f] {
				add("afterlife/", fmt.Errorf("no judgment rules for Faith %q", f))
			}
		}
	}
}

// checkImprintRarity holds the Imprint's effects to the budget of its rarity (ADR 0033).
func (b *Bundle) checkImprintRarity(i *Imprint, f func(format string, args ...any)) {
	c, ok := ImprintCaps[i.Rarity]
	if !ok {
		f("rarity %q must be one of %v", i.Rarity, ImprintRarities)
		return
	}
	over := func(what string, v, limit int) {
		if v > limit || -v > limit {
			f("%s %d is beyond what a %s Imprint may do (%d)", what, v, i.Rarity, limit)
		}
	}
	for _, k := range sortedKeysOf(i.SkillGrowth) {
		over("skill_growth."+k, i.SkillGrowth[k], c.Growth)
	}
	over("heat", i.Heat, c.Heat)
	over("mortality", i.Mortality, c.Mortality)
	over("income", i.Income, c.Income)
	yearly := 0
	for _, v := range i.Yearly {
		yearly += max(v, -v)
	}
	over("yearly (sum)", yearly, c.Yearly)
	for _, k := range sortedKeysOf(i.Start.Stats) {
		over("start."+k, i.Start.Stats[k], c.Start)
	}
	if i.Start.Money > c.Money || -i.Start.Money > c.Money {
		f("start.money %g is beyond what a %s Imprint may do (%g)", i.Start.Money, i.Rarity, c.Money)
	}
	for _, k := range sortedKeysOf(i.Skills) {
		over("skills."+k, i.Skills[k], c.Skills)
	}
	for _, k := range sortedKeysOf(i.CardWeights) {
		over("card_weights."+k, i.CardWeights[k], c.Weights)
	}
	if i.Lives <= MaxImprintLives { // beyond it the Lives range already failed
		over("lives", i.Lives, c.Lives)
	}
}

var summitRef = regexp.MustCompile(`summit\.([a-z_]+)`)

func (b *Bundle) checkImprint(a *Afterlife, i *Imprint, bad func(error)) {
	f := func(format string, args ...any) {
		bad(fmt.Errorf("imprint %q: "+format, append([]any{i.ID}, args...)...))
	}
	if i.ID == "" || i.Name == "" || i.Text == "" || strings.Contains(i.ID, ":") {
		f("needs an id (without ':'), a name and a text")
	}
	if slices.ContainsFunc(a.Imprints, func(o *Imprint) bool { return o != i && o.ID == i.ID }) {
		f("duplicate id")
	}
	if i.Lives < 1 || i.Lives > MaxImprintLives {
		f("lives %d is outside [1,%d]", i.Lives, MaxImprintLives)
	}
	if !slices.Contains(ImprintKinds, i.Kind) {
		f("kind %q must be one of %v", i.Kind, ImprintKinds)
	}
	for s := range i.Start.Stats {
		if !validStat(s) {
			f("start: unknown stat %q", s)
		}
	}
	b.checkImprintRarity(i, f)
	for s := range i.Skills {
		if !slices.Contains(Skills, s) {
			f("skills: unknown skill %q", s)
		}
	}
	if i.Hint == "" {
		f("needs a hint (how it is gained, for the Imprint Book)")
	}
	for s, v := range i.SkillGrowth {
		if !slices.Contains(Skills, s) || v < -90 || v > 300 {
			f("skill_growth: %q %d must be a Skill and within [-90,300]", s, v)
		}
	}
	if i.Heat < -90 || i.Heat > 300 || i.Mortality < -60 || i.Mortality > 150 || i.Income < -90 || i.Income > 300 {
		f("heat and income must be within [-90,300] and mortality within [-60,150]")
	}
	for s, v := range i.Yearly {
		if !validStat(s) || s == StatWealth || v < -5 || v > 5 || v == 0 {
			f("yearly: %q %d must be a Life stat other than wealth, within [-5,5] and not 0", s, v)
		}
	}
	i.earn = compileEnv(i.Earn, func(err error) { f("earn expression %q is invalid: %v", i.Earn, err) })
	lines := map[string]bool{}
	for _, l := range i.Lines {
		if l.ID == "" || l.Name == "" || l.Hint == "" || len(l.Cards) < 2 || lines[l.ID] || strings.Contains(l.ID, ":") {
			f("line %q needs a unique id (without ':'), a name, a hint and at least two cards", l.ID)
		}
		lines[l.ID] = true
	}
	for j := range i.Quests {
		q := &i.Quests[j]
		if lines[q.ID] {
			f("quest %q has the id of a line", q.ID)
		}
		lines[q.ID] = true
		if len(q.Ranks) > 0 || q.Hint == "" {
			f("quest %q: an Imprint's quest has no ranks and needs a hint", q.ID)
		}
		for _, s := range q.Steps {
			if s.Crossing != "" {
				f("quest %q: step %q: an Imprint's quest has no crossing", q.ID, s.ID)
			}
		}
	}
	b.checkQuestLines(i.Quests, nil, a.anyStat, func(format string, args ...any) { f(format, args...) })
	if i.Temperament != "" && !slices.Contains(Temperaments, i.Temperament) {
		f("temperament %q must be one of %v", i.Temperament, Temperaments)
	}
	for _, g := range i.Gifts {
		if !slices.Contains(Skills, g) {
			f("gifts: unknown skill %q", g)
		}
	}
	for k, v := range i.CardWeights {
		kind, _, _ := strings.Cut(k, ":")
		if !(k == "anomaly" || kind == "pursuit" || kind == "scene") || v < -100 || v > 500 {
			f("card_weights: %q %d must be anomaly, pursuit:<id> or scene:<tag>, within [-100,500]", k, v)
		}
	}
	seen := map[string]bool{}
	for j := range i.GateOptions {
		o := &i.GateOptions[j]
		b.checkGateOption(a, o, seen, func(format string, args ...any) { f("gate option %q: "+format, append([]any{o.ID}, args...)...) })
	}
}

func (b *Bundle) checkCosmology(a *Afterlife, c *Cosmology, bad func(error)) {
	f := func(format string, args ...any) {
		bad(fmt.Errorf("cosmology %q: "+format, append([]any{c.ID}, args...)...))
	}
	if c.ID == "" || c.Name == "" {
		f("needs an id and a name")
	}
	ids := map[string]bool{StatMemory: true}
	for _, s := range c.Stats {
		if s.ID == "" || s.Name == "" || ids[s.ID] || s.Start < 0 || s.Start > 100 {
			f("stat %q must have a unique id, a name and a start within [0,100]", s.ID)
		}
		ids[s.ID] = true
	}
	if c.Vital == StatMemory || !ids[c.Vital] {
		f("vital stat %q must be one of the Cosmology's own stats", c.Vital)
	}
	if c.DepthStat != "" && (c.DepthStat == c.Vital || !ids[c.DepthStat] || c.DepthStat == StatMemory) {
		f("depth_stat %q must be a Cosmology stat other than the vital one", c.DepthStat)
	}
	if c.SecondDeathText == "" || c.GateText == "" {
		f("second_death_text and gate_text must not be empty")
	}
	if im := a.Imprint(c.SecondDeathImprint); im == nil {
		f("second_death_imprint: broken reference %q", c.SecondDeathImprint)
	} else if im.Kind != "negative" {
		f("second_death_imprint %q must be a negative Imprint", im.ID)
	}
	gf := func(format string, args ...any) { f("grades: "+format, args...) }
	c.Grades.high, c.Grades.middle = compileWhen(c.Grades.High, gf), compileWhen(c.Grades.Middle, gf)
	if p := c.Potion; p != nil {
		if p.Title == "" || p.Text == "" || p.Drink.Label == "" || p.Drink.Text == "" || p.Refuse.Label == "" || p.Refuse.Text == "" {
			f("potion needs a title, a text and a label and a text for both answers")
		}
		if p.Refuse.Memory < 1 || p.Refuse.Memory > 100 {
			f("potion: refuse.memory %d must be within [1,100]", p.Refuse.Memory)
		}
		if a.Imprint(p.Refuse.Imprint) == nil {
			f("potion: broken reference refuse.imprint=%q", p.Refuse.Imprint)
		}
	}
	for _, r := range a.Realms {
		if r.Cosmology == c.ID {
			return
		}
	}
	f("has no Realm")
}

// checkPursuit validates what every Realm Pursuit has in common (those of a Realm and those of a rank).
func checkPursuit(p *RealmPursuit, cosmo *Cosmology, pf func(string, ...any)) {
	p.program = compileWhen(p.When, pf)
	if cosmo != nil {
		for s := range p.Growth {
			if !slices.Contains(cosmo.StatIDs(), s) {
				pf("growth: unknown stat %q", s)
			}
		}
	}
	for _, m := range p.Meets {
		if !slices.Contains(addableRoles, m.Role) || m.Chance < 0 || m.Chance > 1 {
			pf("meets: role %q or chance %v is invalid", m.Role, m.Chance)
		}
	}
}

// checkMove validates a Realm move or a rank's Offer; from is the Realm it starts in ("" for a rank's Offer).
func checkMove(a *Afterlife, m *Move, cosmo *Cosmology, from string, offerOnly bool, mf func(string, ...any)) {
	if to := a.Realm(m.To); to == nil || (cosmo != nil && to.Cosmology != cosmo.ID) || to.ID == from {
		mf("must lead to another Realm of the same Cosmology")
	}
	switch {
	case m.Kind == MoveOffer:
		if m.Text == "" || m.Label == "" {
			mf("an Offer needs a text and a label")
		}
	case m.Kind == MoveSentence && !offerOnly:
		if m.When == "" || m.Text == "" {
			mf("a Sentence needs a `when` and a text")
		}
	case offerOnly:
		mf("kind %q must be %q", m.Kind, MoveOffer)
	default:
		mf("kind %q must be %q or %q", m.Kind, MoveOffer, MoveSentence)
	}
	if m.Every < 0 || m.After < 0 {
		mf("every and after must not be negative")
	}
	m.program = compileWhen(m.When, mf)
}

func (b *Bundle) checkRealm(a *Afterlife, r *Realm, bad func(error)) {
	f := func(format string, args ...any) {
		bad(fmt.Errorf("realm %q: "+format, append([]any{r.ID}, args...)...))
	}
	if r.ID == "" || r.Name == "" || r.Text == "" || strings.Contains(r.ID, ":") {
		f("needs an id (without ':'), a name and a text")
	}
	for _, o := range a.Realms {
		if o != r && o.ID == r.ID {
			f("duplicate id")
		}
	}
	cosmo := a.Cosmology(r.Cosmology)
	if cosmo == nil {
		f("unknown cosmology %q", r.Cosmology)
	}
	if r.Imprint != "" && a.Imprint(r.Imprint) == nil {
		f("broken reference imprint=%q", r.Imprint)
	}
	defaults := 0
	seen := map[string]bool{}
	for i := range r.Pursuits {
		p := &r.Pursuits[i]
		pf := func(format string, args ...any) { f("pursuit %q: "+format, append([]any{p.ID}, args...)...) }
		if p.ID == "" || p.Name == "" || seen[p.ID] {
			pf("needs a unique id and a name")
		}
		seen[p.ID] = true
		if p.Default {
			defaults++
			if p.When != "" {
				pf("the default Pursuit must be always available")
			}
		}
		checkPursuit(p, cosmo, pf)
	}
	if defaults != 1 {
		f("exactly one Pursuit must be the default, found %d", defaults)
	}
	targets := map[string]bool{}
	for i := range r.Moves {
		m := &r.Moves[i]
		checkMove(a, m, cosmo, r.ID, false, func(format string, args ...any) { f("move to %q: "+format, append([]any{m.To}, args...)...) })
		if m.Kind == MoveOffer && targets[m.To] {
			f("move to %q: one Offer per target Realm", m.To)
		}
		targets[m.To] = targets[m.To] || m.Kind == MoveOffer
	}
	rb := &r.Rebirth
	if rb.After < 0 || rb.Every < 0 || rb.Refusals < 0 {
		f("rebirth: after, every and refusals must not be negative")
	}
	rb.program = compileWhen(rb.When, func(format string, args ...any) { f("rebirth: "+format, args...) })
	if o := r.Abide; o != nil {
		if r.AbideText == "" || o.Label == "" || o.Every < 0 || o.After < 0 {
			f("abide: an Offer to Abide needs a label and the Realm's abide_text")
		}
		o.program = compileWhen(o.When, func(format string, args ...any) { f("abide: "+format, args...) })
	}

	free := 0
	seenOpt := map[string]bool{}
	for i := range r.Gate {
		o := &r.Gate[i]
		if b.checkGateOption(a, o, seenOpt, func(format string, args ...any) { f("gate option %q: "+format, append([]any{o.ID}, args...)...) }) {
			free++
		}
	}
	if free < MinGateOptions {
		f("the Rebirth Gate needs at least %d low options that are always offered (found %d)", MinGateOptions, free)
	}
}

// checkGateOption validates a Rebirth Gate option (of a Realm or an Imprint) and reports whether it is always
// offered at the low grade.
func (b *Bundle) checkGateOption(a *Afterlife, o *GateOption, seen map[string]bool, of func(string, ...any)) bool {
	if o.ID == "" || o.Label == "" || o.CostText == "" || seen[o.ID] || strings.Contains(o.ID, ":") {
		of("needs a unique id (without ':'), a label and a stated cost")
	}
	seen[o.ID] = true
	w := b.World
	if o.Years[0] > o.Years[1] || o.Years[0] < w.From || o.Years[1] > w.LastBirth { // a rebirth is a birth: never after the present
		of("years %v must be an ascending range within %d–%d (last_birth)", o.Years, w.From, w.LastBirth)
	}
	for _, t := range o.Territories {
		if w.Territory(t) == nil {
			of("broken reference territories=%q", t)
		}
	}
	for s := range o.Start.Stats {
		if !validStat(s) {
			of("start: unknown stat %q", s)
		}
	}
	if o.Imprint != "" && a.Imprint(o.Imprint) == nil {
		of("broken reference imprint=%q", o.Imprint)
	}
	if o.Grade != "" && !slices.Contains(Grades, o.Grade) {
		of("grade %q must be one of %v", o.Grade, Grades)
	}
	if o.Standing != "" && !slices.Contains(StandingIDs, o.Standing) {
		of("standing %q must be one of %v", o.Standing, StandingIDs)
	}
	if o.Temperament != "" && !slices.Contains(Temperaments, o.Temperament) {
		of("temperament %q must be one of %v", o.Temperament, Temperaments)
	}
	for _, g := range o.Gifts {
		if !slices.Contains(Skills, g) {
			of("gifts: unknown skill %q", g)
		}
	}
	for s := range o.Skills {
		if !slices.Contains(Skills, s) {
			of("skills: unknown skill %q", s)
		}
	}
	o.program = compileWhen(o.When, of)
	return o.When == "" && GradeRank(o.Grade) == 0
}

// checkGateParentWork checks, once the Occupations are loaded, that every Rebirth Gate option's parent_work names one.
func (b *Bundle) checkGateParentWork(bad func(error)) {
	if b.Afterlife == nil || len(b.Occupations) == 0 { // a stripped sandbox without occupations.yml
		return
	}
	check := func(opts []GateOption) {
		for _, o := range opts {
			if o.ParentWork != "" && b.Occupation(o.ParentWork) == nil {
				bad(fmt.Errorf("gate option %q: broken reference parent_work=%q", o.ID, o.ParentWork))
			}
		}
	}
	for _, r := range b.Afterlife.Realms {
		check(r.Gate)
	}
	for _, im := range b.Afterlife.Imprints {
		check(im.GateOptions)
	}
}

func (b *Bundle) checkJudgment(a *Afterlife, j *Judgment, covered map[string]bool, bad func(error)) {
	f := func(format string, args ...any) {
		bad(fmt.Errorf("judgment of %v: "+format, append([]any{j.Faiths}, args...)...))
	}
	if a.Cosmology(j.Cosmology) == nil {
		f("unknown cosmology %q", j.Cosmology)
	}
	if len(j.Faiths) == 0 {
		f("needs at least one Faith")
	}
	for _, fa := range j.Faiths {
		if !slices.Contains(FaithIDs, fa) || fa == "none" {
			f("%q is not a Faith that can be judged ('none' is mapped to folk)", fa)
		}
		if len(j.Branches) == 0 {
			if covered[fa] {
				f("Faith %q already has judgment rules", fa)
			}
			covered[fa] = true
		}
		for _, br := range j.Branches {
			if covered[fa+"/"+br] {
				f("branch %q of Faith %q already has judgment rules", br, fa)
			}
			covered[fa+"/"+br] = true
		}
	}
	if len(j.Rules) == 0 || j.Rules[len(j.Rules)-1].When != "" {
		f("the last rule must have no condition, so every Life is judged")
	}
	for i := range j.Rules {
		r := &j.Rules[i]
		if r.Text == "" {
			f("rule %d needs a text", i)
		}
		if realm := a.Realm(r.Realm); realm == nil || realm.Cosmology != j.Cosmology {
			f("rule %d: %q is not a Realm of the Cosmology %q", i, r.Realm, j.Cosmology)
		}
		if r.When != "" {
			prog, err := compileJudgmentCond(r.When)
			if err != nil {
				f("rule %d: when expression %q is invalid: %v", i, r.When, err)
			}
			r.program = prog
		}
	}
}
