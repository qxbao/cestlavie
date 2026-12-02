package engine

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"cestlavie/server/content"
)

// Stage is where a Soul is in its cycle: Life → Judgment → Afterlife → Rebirth Gate → (Imprints) → Life…
type Stage string

const (
	StageLife      Stage = "life"
	StageJudgment  Stage = "judgment"  // a finished Life awaits the player to step into the verdict
	StageAfterlife Stage = "afterlife" // playing in a Realm
	StageGate      Stage = "gate"      // choosing a rebirth option (or forced to take the only one)
	StagePotion    Stage = "potion"    // the option is taken; drink the Cosmology's potion (forget) or refuse it (remember)
	StageImprint   Stage = "imprint"   // a fourth Imprint arrived: choose one to drop
	StageDissolved Stage = "dissolved" // deliberate atheism: the Soul is gone, the only end
	StageAbiding   Stage = "abiding"   // Abiding on a throne: the Soul left the Cycle, the other end
	StageEnd       Stage = "end"       // the End of the Three Worlds: cross the Kalpa or Abide
	StageKalpa     Stage = "kalpa"     // the Kalpa has turned: a scene before the first Life of the new Kalpa
)

// Choice ids of the scenes between stages.
const (
	ChoiceContinue = "continue" // leave the Judgment scene
	ChoiceStay     = "stay"     // leave a chosen Rebirth Gate unused
	ChoiceDrink    = "drink"    // drink the potion at the Gate: the past-life memory is wiped
	ChoiceRefuse   = "refuse"   // refuse it: the memory is kept, at a cost
	ChoiceCross    = "cross"    // at the End of the Three Worlds: cross the Kalpa
	ChoiceAbide    = "abide"    // at the End of the Three Worlds: use the collapse to Abide or reach Buddhahood
)

// HeldImprint is an Imprint a Soul holds and the Lives it still lasts.
type HeldImprint struct {
	ID   string `json:"id"`
	Left int    `json:"left"`
	From string `json:"from,omitempty"` // the Realm it was gained in ("" when the Soul started with it or a Life earned it)
	Life int    `json:"life,omitempty"` // the Life whose Afterlife gave it, or that earned it (0 when the Soul started with it)
	// Earned marks an Imprint a Life earned while alive (ADR 0030).
	Earned bool `json:"earned,omitempty"`
}

// GateOption is a rebirth option as the player sees it.
type GateOption struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	CostText string `json:"cost_text"`
}

// Gate is an open Rebirth Gate: a chosen one offers 2–3 options with costs; a forced one (second
// death) holds exactly one random option.
type Gate struct {
	Forced  bool         `json:"forced"`
	Grade   string       `json:"grade"` // the Afterlife Record's grade: low, middle or high (a forced Gate is low)
	Options []GateOption `json:"options"`
	opts    []content.GateOption
}

// Soul is the player's whole cycle: Lives and Afterlives chained through one action log. Like a Life
// it is a function of (seed, first birth, content version, action log): Replay rebuilds it exactly.
type Soul struct {
	c             *content.Bundle
	seed          uint64
	lives         int // Lives started so far, the current one included
	kalpa         int // the Kalpa the Soul lives in (1 = the first)
	life          *Life
	after         *Afterlife
	stage         Stage
	imprints      []HeldImprint
	memory        int // the shared past-life memory, carried between Afterlives
	verdict       *Verdict
	gate          *Gate
	grng          *rand.Rand          // the draws of the open Gate: forced option, then year and Territory
	rebirth       *content.GateOption // the option taken, until the next Life starts
	incoming      []string            // Imprints waiting to be taken
	waiting       []string            // Imprints a Life earned that found no room: they come with the next Gate's (ADR 0030)
	forced        string              // the second-death Imprint waiting: it cannot be refused
	from          string              // where the waiting Imprints come from (the Realm's name)
	kin           []Kin               // the player's other Souls, as recorded input (see KinAction)
	gentle        bool                // "Bớt cảnh nặng" (safety.go)
	gentlePending *bool               // a change of it that waits for the next answer
	records       []LifeRecord        // the Chronicle entry of each Life
	heir          *Kin                // the lineage the open Gate may be born into
	seen          Kin                 // the lineage of the last Afterlife, once it is over
	tracing       bool                // keep the years of the current Life and its Afterlife (replays only)
	trace         []Year
	cardsSeen     map[string]bool // card ids met in finished Lives: drawn less often in later Lives (repetition control)
	taken         []TakenChoice   // the cards answered in the current Life and its Afterlife (replays only)
	replayAt      int             // the index in the action log of the action being replayed (replays only)
}

// TakenChoice is a card the player answered, with where it sits among the PlayedYears: it follows
// the first After years. Title and Label are empty for a dated work action and for a purchase.
type TakenChoice struct {
	After     int // how many PlayedYears came before the answer
	Age       int // age (or year in the Realm) of the last year played when it was answered
	HasAge    bool
	Afterlife bool
	Title     string
	Label     string
	Outcome   []Entry
	Kind      string // "" for a card, a work action or a purchase; "pursuit" for a change of Pursuit
	// Action is the answer's index in the action log, Card the card it answered and Others the card's other choices:
	// what a "what if" branch needs to cut the log there and answer otherwise (turning.go).
	Action int
	Card   string
	Others []ChoiceOption
}

// TakenChoices returns the answers given in the current Life and its Afterlife so far, in order. Only
// a Soul rebuilt by a Replay function keeps them. Each one follows the first After of PlayedYears.
func (s *Soul) TakenChoices() []TakenChoice { return slices.Clone(s.taken) }

// record keeps an answered card when the Soul traces its years. A choice that started a new Life
// (and so cleared the trace) belongs to the old one and is left out.
func (s *Soul) record(lives int, title, label string, entries []Entry, card string, others []ChoiceOption) {
	if !s.tracing || s.lives != lives || (title == "" && len(entries) == 0) {
		return
	}
	t := TakenChoice{After: len(s.trace), Title: title, Label: label, Outcome: entries, Action: s.replayAt, Card: card, Others: others}
	if n := len(s.trace); n > 0 {
		t.Age, t.HasAge, t.Afterlife = s.trace[n-1].Age, true, s.trace[n-1].RealmID != ""
	}
	s.taken = append(s.taken, t)
}

// recordPursuit keeps a change of Pursuit as a ledger line ("main|secondary" ids; the client names them).
func (s *Soul) recordPursuit(main, second string) {
	if !s.tracing {
		return
	}
	t := TakenChoice{After: len(s.trace), Label: main + "|" + second, Kind: "pursuit"}
	if n := len(s.trace); n > 0 {
		t.Age, t.HasAge, t.Afterlife = s.trace[n-1].Age, true, s.trace[n-1].RealmID != ""
	}
	s.taken = append(s.taken, t)
}

// wireTrace points the running Life and Afterlife at the trace.
func (s *Soul) wireTrace() {
	if !s.tracing {
		return
	}
	s.life.rec = &s.trace
	if s.after != nil {
		s.after.rec = &s.trace
	}
}

// PlayedYears returns the years the current Life, and its Afterlife so far, have simulated, in order.
// Only a Soul rebuilt by a Replay function keeps them. A year that still holds an unanswered card is
// left out: Advance returns it again.
func (s *Soul) PlayedYears() []Year {
	out := slices.Clone(s.trace)
	if n := len(out); n > 0 && out[n-1].Decision != nil && s.Pending() != nil &&
		(s.stage == StageLife || s.stage == StageAfterlife) {
		out = out[:n-1]
	}
	return out
}

func newRand(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)) }

// mix derives the seed of one piece of the cycle; the first Life keeps the Soul's seed itself.
func mix(seed uint64, n int, salt uint64) uint64 {
	return seed ^ uint64(n)*0x9e3779b97f4a7c15 ^ salt*0xbf58476d1ce4e5b9
}

// StartSoul begins a Soul with its first Life (the zero Birth draws it, as for Start).
func StartSoul(c *content.Bundle, seed uint64, b Birth) (*Soul, error) {
	l, err := Start(c, seed, b)
	if err != nil {
		return nil, err
	}
	return &Soul{c: c, seed: seed, lives: 1, kalpa: 1, life: l, stage: StageLife}, nil
}

// ReplaySoul rebuilds a Soul from seed + first birth + action log, stopping right after the last action.
// The log holds the same entries as for a Life (card choices, PursuitAction) plus the choices made in
// the scenes between stages. Pass the resolved Origin year and Territory as the Birth.
func ReplaySoul(c *content.Bundle, seed uint64, b Birth, log []string) (*Soul, error) {
	return ReplaySoulBeforeChoice(c, seed, b, log, "")
}

// ReplaySoulBeforeChoice rebuilds the logged state for a proposed choice. An Afterlife spending
// choice can stop the latest capped Advance at the year the player actually reached.
func ReplaySoulBeforeChoice(c *content.Bundle, seed uint64, b Birth, log []string, choice string) (*Soul, error) {
	return replaySoul(c, seed, b, log, choice, 0, nil, 0, nil)
}

// LifePosition records the visible end of a Life replay, which can be ahead of the last logged choice.
type LifePosition struct {
	Year        int
	Status      Status
	ThroughYear bool // show the state after this year, without replaying any later action
}

// ReplaySoulLife rebuilds a selected Life through its saved position, including the effects of prior Lives.
func ReplaySoulLife(c *content.Bundle, seed uint64, b Birth, log []string, no int, position LifePosition) (*Life, LifeRecord, error) {
	if no < 1 {
		return nil, LifeRecord{}, fmt.Errorf("invalid Life number: %d", no)
	}
	var life *Life
	var cutoff int
	if position.ThroughYear {
		cutoff = position.Year
	}
	s, err := replaySoul(c, seed, b, log, "", no, &life, cutoff, nil)
	if err != nil {
		return nil, LifeRecord{}, err
	}
	if s.lives == no {
		if cutoff != 0 {
			s.advanceLifeThrough(cutoff)
		} else if s.stage == StageLife && (position.Year > s.life.Year() ||
			(position.Year == s.life.Year() && position.Status != "" && position.Status != s.life.Status())) {
			s.Advance()
		}
		life = s.life
	}
	if life == nil {
		return nil, LifeRecord{}, fmt.Errorf("no Life numbered %d", no)
	}
	records := s.Chronicle()
	if no <= len(records) {
		return life, records[no-1], nil
	}
	year := life.Year()
	if cutoff != 0 {
		// A year without a pending card leaves the engine cursor at the next year.
		year = min(year, cutoff)
	}
	return life, LifeRecord{
		Identity: life.Identity(), No: no, BirthYear: life.Origin().Year, Territory: life.Origin().Territory,
		Faith: life.Faith(), Age: year - life.Origin().Year, Kalpa: s.Kalpa(), Scenarios: life.Scenarios(),
	}, nil
}

func (s *Soul) advanceLifeThrough(year int) {
	for s.stage == StageLife && s.life.Status() == Running && s.life.Pending() == nil && s.life.Year() <= year {
		s.life.step()
		if s.life.Status() == Dead {
			s.endLife()
		}
	}
}

func (s *Soul) canReplayAtCutoff(action string, year int) bool {
	if s.stage != StageLife || action == AdvanceAction {
		return false
	}
	kind, rest, _ := strings.Cut(action, ":")
	switch kind {
	case "focus", "pursuit", "work", "invest":
		date, _, _ := strings.Cut(rest, ":")
		at, err := strconv.Atoi(date)
		return err == nil && at <= year
	}
	if _, ok := parseKinAction(action); ok {
		return false
	}
	if _, ok := parseGentleAction(action); ok {
		return true
	}
	if IsKinUpdate(action) {
		return s.life.Year() <= year
	}
	s.advanceLifeThrough(year)
	return s.stage == StageLife && s.life.Pending() != nil && s.life.Year() <= year
}

// LifeSeed gives the seed of a Life by its number in the Soul, including for archived records.
func LifeSeed(soulSeed uint64, no int) uint64 {
	if no == 1 {
		return soulSeed
	}
	return mix(soulSeed, no-1, 1)
}

// replaySoul plays log. An answer logged with its card (ADR 0024) must meet that card, or the replay stops there; with
// annotate (a copy of log) each bare answer is written back joined to the card it met.
func replaySoul(c *content.Bundle, seed uint64, b Birth, log []string, choice string, lifeNo int, selected **Life, cutoff int, annotate []string) (*Soul, error) {
	s, err := StartSoul(c, seed, b)
	if err != nil {
		return nil, err
	}
	s.tracing = true
	s.wireTrace()
	for i, id := range log {
		if done, err := s.replayGentle(i, id); err != nil {
			return nil, err
		} else if done {
			continue
		}
		if imprint, ok := strings.CutPrefix(id, birthImprintPfx); ok {
			if !birthEntries(log[:i]) {
				return nil, fmt.Errorf("replay action #%d: birth-imprint comes before anything happens", i)
			}
			if err := s.SetBirthImprint(imprint); err != nil {
				return nil, fmt.Errorf("replay action #%d: %w", i, err)
			}
			continue
		}
		if birthEntries(log[:i]) && strings.HasPrefix(id, birthKinPrefix+kinPrefix) {
			kin, ok := parseKinAction(strings.TrimPrefix(id, birthKinPrefix))
			if !ok {
				return nil, fmt.Errorf("replay action #0: invalid birth Kin")
			}
			s.SetKin(kin)
			continue
		}
		if lifeNo > 0 {
			if s.lives > lifeNo {
				break
			}
			if s.lives == lifeNo {
				*selected = s.life
				if cutoff != 0 && !s.canReplayAtCutoff(id, cutoff) {
					break
				}
			}
		}
		if year, focus, ok := parseFocusAction(id); ok {
			if err := s.setFocus(year, focus, false); err != nil {
				return nil, fmt.Errorf("replay action #%d: %w", i, err)
			}
			continue
		}
		if isWorkAction(id) {
			if _, err := s.ApplyWorkAction(id); err != nil {
				return nil, fmt.Errorf("replay action #%d: %w", i, err)
			}
			continue
		}
		if year, main, second, ok := parsePursuitAction(id); ok {
			if err := s.SetPursuit(year, main, second); err != nil {
				return nil, fmt.Errorf("replay action #%d: %w", i, err)
			}
			continue
		}
		if k, ok := parseKinAction(id); ok {
			s.AdvanceToDecision() // live play recorded it at Judgment, after the Life ran to its end
			s.SetKin(k)
			continue
		}
		if IsKinUpdate(id) {
			kin, ok := parseKinAction(strings.TrimPrefix(id, kinUpdatePrefix))
			if !ok {
				return nil, fmt.Errorf("replay action #%d: invalid Kin update", i)
			}
			s.UpdateKin(kin)
			continue
		}
		if id == AdvanceAction {
			next := choice
			if i+1 < len(log) {
				next = log[i+1]
			}
			if s.stage == StageAfterlife && s.after.inNextStretch(next) {
				s.AdvanceForChoice(next)
			} else {
				s.Advance()
			}
			continue
		}
		id, card, annotated := cutCard(id)
		s.AdvanceForChoice(id)
		if annotated && card != "" {
			if p := s.Pending(); p == nil || p.EventID != card {
				return nil, fmt.Errorf("replay action #%d: the answer was given to card %q, which is no longer drawn here", i, card)
			}
		}
		if annotate != nil && !annotated && isAnswer(id) {
			card := "" // "<choice>@" is an answer known to have no card to check
			if p := s.Pending(); p != nil {
				card = p.EventID
			}
			annotate[i] = id + cardSep + card
		}
		s.replayAt = i
		if _, err := s.Choose(id); err != nil {
			return nil, fmt.Errorf("replay action #%d: %w", i, err)
		}
	}
	if choice != "" {
		s.AdvanceForChoice(choice)
	}
	return s, nil
}

// birthEntries reports whether every entry is a setting a new Soul starts with (gentle, then a starting Imprint).
func birthEntries(log []string) bool {
	for _, id := range log {
		if !strings.HasPrefix(id, birthGentlePfx) && !strings.HasPrefix(id, birthImprintPfx) {
			return false
		}
	}
	return true
}

const birthKinPrefix = "birth-"

// BirthKinAction records the open Souls known before a newly created Soul plays its first Life.
func BirthKinAction(kin []Kin) string { return birthKinPrefix + KinAction(kin) }

const kinUpdatePrefix = "update-"

// KinUpdateAction records the Kin available when the next batch of years is simulated.
func KinUpdateAction(kin []Kin) string { return kinUpdatePrefix + KinAction(kin) }

// IsKinUpdate reports whether the entry records a batch's Kin.
func IsKinUpdate(action string) bool { return strings.HasPrefix(action, kinUpdatePrefix+kinPrefix) }

// UpdateKin updates eligibility for future years. A decision already drawn keeps its options.
func (s *Soul) UpdateKin(kin []Kin) {
	s.SetKin(kin)
	if s.stage == StageAfterlife {
		s.after.familiar = len(s.kin)
	}
}

// AdvanceAction is the action-log entry of an Afterlife stretch the client has played to its cap
// without a decision, so a replay resumes after it instead of repeating it.
const AdvanceAction = content.AdvanceAction // content refuses it as a choice id

// Content returns the content the Soul is played with.
func (s *Soul) Content() *content.Bundle { return s.c }

// Stage returns where the Soul is in its cycle.
func (s *Soul) Stage() Stage { return s.stage }

// Life returns the Life being lived, or the one that just ended while the Soul is between Lives.
func (s *Soul) Life() *Life { return s.life }

// Afterlife returns the Afterlife being played, also while its Rebirth Gate is open (nil otherwise).
func (s *Soul) Afterlife() *Afterlife {
	if s.stage != StageAfterlife && s.stage != StageGate && s.stage != StagePotion && s.stage != StageAbiding && s.stage != StageEnd && s.stage != StageKalpa {
		return nil
	}
	return s.after
}

// Verdict returns the Judgment of the Life that just ended (nil before it, and once the Soul is reborn).
func (s *Soul) Verdict() *Verdict { return s.verdict }

// Gate returns the open Rebirth Gate (nil outside the Gate stage).
func (s *Soul) Gate() *Gate {
	if s.stage != StageGate {
		return nil
	}
	return s.gate
}

// Imprints returns the Imprints the Soul holds.
func (s *Soul) Imprints() []HeldImprint { return slices.Clone(s.imprints) }

// Arriving returns the id of the fourth Imprint waiting for the drop-one choice ("" if none).
func (s *Soul) Arriving() string {
	if s.stage != StageImprint {
		return ""
	}
	return s.incoming[0]
}

// Memory returns the shared past-life memory the Soul carries.
func (s *Soul) Memory() int { return s.memory }

// Kalpa returns the Kalpa the Soul lives in (1 = the first).
func (s *Soul) Kalpa() int { return s.kalpa }

// WorldLine returns the ids of the scenarios of the Soul's World Line in its Kalpa.
func (s *Soul) WorldLine() []string {
	out := []string{}
	for _, sc := range DrawWorldLine(s.c, s.seed, s.kalpa) {
		out = append(out, sc.ID)
	}
	return out
}

// Lives returns how many Lives the Soul has started.
func (s *Soul) Lives() int { return s.lives }

// Advance simulates the current Life or Afterlife up to the next event card, the end of the Life, the
// Rebirth Gate or the second death, and returns the years run. In the scenes between stages it returns
// nothing: the player answers with Choose.
func (s *Soul) Advance() []Year {
	return s.advance(false)
}

// AdvanceWithSpending includes the spending quotes for each year of a batch sent to the client.
func (s *Soul) AdvanceWithSpending() []Year {
	return s.advance(true)
}

func (s *Soul) advance(quoteSpending bool) []Year {
	switch s.stage {
	case StageLife:
		years := s.life.advance(quoteSpending)
		if s.life.Status() == Dead {
			s.endLife()
		}
		return years
	case StageAfterlife:
		years := s.after.advance(quoteSpending)
		s.settle()
		return years
	case StageJudgment:
		if y := s.life.takeFinalYear(); y != nil {
			return []Year{*y}
		}
	}
	return nil
}

// AdvanceToDecision keeps advancing until there is a decision to answer (Pending is not nil): a long
// Afterlife stretch without an event card takes several Advance calls.
func (s *Soul) AdvanceToDecision() {
	// Bounded: a Realm whose content never offers a card must not hang the server. The bound is far
	// beyond any real stretch, so it only trips on broken content.
	for range maxAdvanceRounds {
		if s.Pending() != nil || len(s.Advance()) == 0 {
			return
		}
	}
}

// maxAdvanceRounds bounds AdvanceToDecision (each round is one capped stretch of years).
const maxAdvanceRounds = 200

// stagePicture is the scene of a stage between a Life and the next: the Realm of the verdict at Judgment,
// the Realm the Soul is leaving afterwards.
func (s *Soul) stagePicture() *Picture {
	switch {
	case s.stage == StageJudgment && s.verdict != nil:
		p := &Picture{Kind: PictureAfterlife, Realm: s.verdict.Realm, Focal: s.c.Scene.StageFocal[string(StageJudgment)]}
		if r := s.c.Afterlife.Realm(s.verdict.Realm); r != nil {
			p.Depth = r.Depth
		}
		return p
	case s.after != nil:
		return s.after.picture(nil)
	}
	return &Picture{Kind: PictureAfterlife}
}

// Pending returns the decision to answer now: an event card, or the scene of a stage (Judgment, Rebirth
// Gate, Imprint drop). Nil while the clock can run.
func (s *Soul) Pending() *Decision {
	t := s.c.Afterlife.Texts
	switch s.stage {
	case StageLife:
		return s.life.Pending()
	case StageAfterlife:
		return s.after.Pending()
	case StageJudgment:
		title := t.JudgmentTitle
		if s.verdict.Dissolution {
			title = t.DissolutionTitle
		}
		return &Decision{EventID: "judgment", Title: title, Text: s.verdict.Text, Picture: s.stagePicture(),
			Choices: []ChoiceOption{{ID: ChoiceContinue, Label: t.JudgmentContinue}}}
	case StageEnd:
		e := &s.c.Afterlife.EndOfWorlds
		return &Decision{EventID: EndOfWorldsEvent, Title: e.Title, Text: e.SceneText, Picture: s.stagePicture(),
			Choices: []ChoiceOption{{ID: ChoiceAbide, Label: e.Abide.Label, EndsSoul: true}, {ID: ChoiceCross, Label: e.Cross.Label}}}
	case StageKalpa:
		e := &s.c.Afterlife.EndOfWorlds
		return &Decision{EventID: "kalpa", Title: e.Title, Text: e.Cross.Text, Picture: s.stagePicture(),
			Choices: []ChoiceOption{{ID: ChoiceContinue, Label: t.JudgmentContinue}}}
	case StageGate:
		d := &Decision{EventID: "gate", Title: t.GateTitle, Text: t.GateText, Picture: s.stagePicture()}
		for _, o := range s.gate.Options {
			d.Choices = append(d.Choices, ChoiceOption{ID: o.ID, Label: o.Label})
		}
		if !s.gate.Forced {
			d.Choices = append(d.Choices, ChoiceOption{ID: ChoiceStay, Label: t.GateStay})
		}
		return d
	case StagePotion:
		p := s.after.cosmo.Potion
		return &Decision{EventID: "potion", Title: p.Title, Text: p.Text, Picture: s.stagePicture(),
			Choices: []ChoiceOption{{ID: ChoiceDrink, Label: p.Drink.Label}, {ID: ChoiceRefuse, Label: p.Refuse.Label}}}
	case StageImprint:
		d := &Decision{EventID: "imprint", Title: t.ImprintTitle, Text: t.ImprintText, Picture: s.stagePicture()}
		for _, h := range s.imprints {
			d.Choices = append(d.Choices, ChoiceOption{ID: h.ID, Label: s.c.Afterlife.Imprint(h.ID).Name})
		}
		if s.incoming[0] != s.forced { // a forced cost (second death, refused soup) cannot be refused
			d.Choices = append(d.Choices, ChoiceOption{ID: s.incoming[0], Label: s.c.Afterlife.Imprint(s.incoming[0]).Name})
		}
		return d
	}
	return nil
}

// Choose answers Pending: an event card of the Life or Afterlife, the Judgment scene, a Rebirth Gate
// option (or ChoiceStay) or the Imprint to drop.
func (s *Soul) Choose(id string) ([]Entry, error) {
	var title, label, card string
	var others []ChoiceOption
	// A purchase is answered in a dialog, not on the pending card.
	if p := s.Pending(); s.tracing && p != nil && !isInvestmentAction(id) && !strings.HasPrefix(id, afterlifeSpendPrefix) {
		title, card = p.Title, p.EventID
		for _, c := range p.Choices {
			if c.ID == id {
				label = c.Label
			} else {
				others = append(others, c)
			}
		}
	}
	lives := s.lives
	entries, err := s.choose(id)
	if err == nil {
		s.record(lives, title, label, entries, card, others)
		for _, e := range entries {
			if main, second, ok := strings.Cut(e.Pursuit, "|"); ok && s.lives == lives {
				s.recordPursuit(main, second)
			}
		}
	}
	return entries, err
}

func (s *Soul) choose(id string) ([]Entry, error) {
	s.applyGentle()
	if isInvestmentAction(id) && s.stage != StageLife {
		return nil, fmt.Errorf("investment requires a living Life")
	}
	if strings.HasPrefix(id, afterlifeSpendPrefix) {
		return s.spendAfterlifeMoney(id)
	}
	switch s.stage {
	case StageLife:
		entries, err := s.life.Choose(id)
		if err == nil && s.life.Status() == Dead { // a death by choice: Judgment follows, the death year is still to be told
			s.endLife()
		}
		return entries, err
	case StageAfterlife:
		entries, err := s.after.Choose(id)
		if err == nil {
			s.settle() // an accepted Offer may end the Afterlife (rebirth, Abiding)
		}
		return entries, err
	case StageJudgment:
		return s.leaveJudgment(id)
	case StageGate:
		return s.takeGate(id)
	case StagePotion:
		return s.takePotion(id)
	case StageEnd:
		return s.leaveEnd(id)
	case StageKalpa:
		if id != ChoiceContinue {
			return nil, fmt.Errorf("choice %q does not belong to the turn of the Kalpa", id)
		}
		s.reborn()
		return []Entry{}, nil
	case StageImprint:
		return s.dropImprint(id)
	}
	return nil, fmt.Errorf("nothing to choose (stage %s)", s.stage)
}

// ApplyWorkAction applies a dated action to the current Life.
func (s *Soul) ApplyWorkAction(action string) ([]Entry, error) {
	if s.stage != StageLife {
		return nil, fmt.Errorf("work actions require a living Life")
	}
	lives := s.lives
	entries, err := s.life.ApplyWorkAction(action)
	if s.life.Status() == Dead {
		s.endLife()
	}
	if err == nil {
		s.record(lives, "", "", entries, "", nil)
	}
	return entries, err
}

// SetFocus changes the current Life's Focus, as for Life.SetFocus.
func (s *Soul) SetFocus(year int, id string) error { return s.setFocus(year, id, true) }

func (s *Soul) setFocus(year int, id string, strict bool) error {
	if s.stage != StageLife {
		return fmt.Errorf("Focus changes require a living Life")
	}
	err := s.life.setFocus(year, id, strict)
	if s.life.Status() == Dead {
		s.endLife()
	}
	return err
}

// SetPursuit changes the Pursuit of the Life, or the Realm Pursuit of the Afterlife, as for Life.SetPursuit.
func (s *Soul) SetPursuit(year int, main, second string) error {
	switch s.stage {
	case StageLife:
		err := s.life.SetPursuit(year, main, second)
		if err == nil {
			s.recordPursuit(main, second)
		}
		if s.life.Status() == Dead {
			s.endLife()
		}
		return err
	case StageAfterlife:
		err := s.after.SetPursuit(year, main, second)
		if err == nil {
			s.recordPursuit(main, second)
		}
		s.settle()
		return err
	}
	return fmt.Errorf("no Pursuit to change (stage %s)", s.stage)
}

// endLife closes a finished Life: the Imprints it carried fade by one Life and Judgment decides.
func (s *Soul) endLife() {
	kept := s.imprints[:0]
	for _, h := range s.imprints {
		if h.Left--; h.Left > 0 {
			kept = append(kept, h)
		}
	}
	s.imprints = kept
	l := s.life
	s.takeEarned(l.earnedAtEnd())
	if s.cardsSeen == nil {
		s.cardsSeen = map[string]bool{}
	}
	l.markSeen(s.cardsSeen)
	s.verdict = judgeAs(s.c, l.Origin().Territory, l.Faith(), l.Branch(), l.Atheist(), l.Stats().Devotion, l.Age(), l.Deeds(), l.deathCause, l.factEnv(),
		l.hasAlive(content.RoleSpouse) || l.hasAlive(content.RoleChild))
	s.stage = StageJudgment
	faith, _, _ := strings.Cut(s.verdict.Faith, ":")
	rec := LifeRecord{Identity: l.Identity(), No: s.lives, BirthYear: l.Origin().Year, Territory: l.Origin().Territory, Faith: faith, Age: l.Age(),
		Realm: s.verdict.Realm, Realms: []string{}, Kalpa: s.kalpa, Scenarios: l.Scenarios()}
	for _, sh := range l.Shifts() {
		if sh.Life == l.lifeNo {
			rec.Shifts = append(rec.Shifts, sh)
		}
	}
	if lg := l.Legacy(); lg != nil {
		rec.Legacy = *lg
	}
	s.records = append(s.records, rec)
}

// takeEarned holds the Imprints the ended Life earned (ADR 0030): one already held is renewed, one that finds no room
// waits for the next Gate and its drop-one choice.
func (s *Soul) takeEarned(ids []string) {
	for _, id := range ids {
		im := s.c.Afterlife.Imprint(id)
		switch i := slices.IndexFunc(s.imprints, func(h HeldImprint) bool { return h.ID == id }); {
		case i >= 0:
			s.imprints[i].Left = im.Lives
		case len(s.imprints) < content.MaxImprints:
			s.imprints = append(s.imprints, HeldImprint{ID: id, Left: im.Lives, Life: s.lives, Earned: true})
			if im.WipeMemory {
				s.memory = 0
			}
		default:
			s.waiting = append(s.waiting, id)
		}
	}
}

func (s *Soul) leaveJudgment(id string) ([]Entry, error) {
	if id != ChoiceContinue {
		return nil, fmt.Errorf("choice %q does not belong to the Judgment", id)
	}
	e := Entry{EventID: "judgment", Text: s.verdict.Text}
	if s.verdict.Dissolution {
		s.stage = StageDissolved
		s.closeRecord(EndingDissolved)
		return []Entry{e}, nil
	}
	if s.life.endFired { // the three worlds collapsed with the Life: no Afterlife, the Soul meets the End scene
		s.stage = StageEnd
		return []Entry{e}, nil
	}
	in := afterIn{
		death: deathInfo{year: s.life.Year(), terr: s.life.terr, figures: s.life.Figures(), facts: maps.Clone(s.life.facts),
			faith: s.life.Faith(), standing: s.life.Origin().Standing, worldLine: s.life.worldLine,
			origin: s.life.Origin().Territory, age: s.life.Age(), cause: s.life.deathCause},
		endSeen:  s.life.endFired,
		familiar: len(s.kin),
		seen:     maps.Clone(s.cardsSeen),
	}
	if s.verdict.Role != "" {
		in.role = s.c.Afterlife.Role(s.verdict.Role)
	}
	s.after = startAfterlife(s.c, mix(s.seed, s.lives-1, 2), s.verdict.Realm, s.memory, in)
	for _, h := range s.imprints {
		s.after.held = append(s.after.held, h.ID)
	}
	s.wireTrace()
	e.AfterlifeMoneyChange = s.after.endow(s.life)
	s.stage = StageAfterlife
	return []Entry{e}, nil
}

// settle moves the Soul on when its Afterlife has ended: a forced Gate after the second death or an overthrow,
// a chosen Gate, or Abiding.
func (s *Soul) settle() {
	switch s.after.Status() {
	case Dead:
		s.openGate(true)
	case AtGate:
		s.openGate(false)
	case Abiding:
		s.stage = StageAbiding
		s.closeRecord(EndingAbiding)
	case AtEnd:
		s.stage = StageEnd
	}
}

// gateOptionView is an option of the Gate as the player reads it: its cost, then where and when the next Life is
// born (the countries of its Territories and its era), so a choice is not made blind.
func gateOptionView(c *content.Bundle, o content.GateOption) GateOption {
	var names []string
	for _, id := range o.Territories {
		t := c.World.Territory(id)
		if t == nil {
			continue
		}
		name := t.NameAt(o.Years[0])
		for _, country := range c.World.Countries {
			if country.ID == t.Country {
				name = country.NameVI
			}
		}
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	where := "bất cứ đâu trên thế gian"
	if len(names) > 0 {
		where = strings.Join(names, ", ")
	}
	when := ""
	switch {
	case o.Years[0] > 0 && o.Years[0] == o.Years[1]:
		when = fmt.Sprintf(", năm %d", o.Years[0])
	case o.Years[0] > 0:
		when = fmt.Sprintf(", khoảng %d–%d", o.Years[0], o.Years[1])
	}
	text := strings.TrimSpace(o.CostText + " Nơi đến: " + where + when + ".")
	return GateOption{ID: o.ID, Label: o.Label, CostText: text}
}

// openGate opens the Rebirth Gate of the Realm the Afterlife ended in. A forced Gate (second death)
// holds one random option; a chosen one the options the Afterlife qualifies for.
func (s *Soul) openGate(forced bool) {
	s.stage = StageGate
	s.grng = newRand(mix(s.seed, s.lives-1, 3))
	grade := "low"
	if !forced {
		grade = s.after.Grade()
	}
	opts := s.after.GateOptions(grade)
	if forced {
		all := s.after.gateEligible(grade)
		opts = []content.GateOption{all[s.grng.IntN(len(all))]}
	}
	s.heir = nil
	if !forced {
		if s.heir = s.lineageHeir(); s.heir != nil {
			opts = append(slices.Clone(opts), s.lineageOption())
		}
	}
	g := &Gate{Forced: forced, Grade: grade, opts: opts}
	for _, o := range opts {
		g.Options = append(g.Options, gateOptionView(s.c, o))
	}
	s.gate = g
}

func (s *Soul) takeGate(id string) ([]Entry, error) {
	if id == ChoiceStay && !s.gate.Forced {
		s.after.closeGate()
		s.stage, s.gate = StageAfterlife, nil
		return []Entry{}, nil
	}
	i := slices.IndexFunc(s.gate.opts, func(o content.GateOption) bool { return o.ID == id })
	if i < 0 {
		return nil, fmt.Errorf("option %q does not belong to the Rebirth Gate", id)
	}
	return s.takeGateOption(s.gate.opts[i]), nil
}

func (s *Soul) takeGateOption(opt content.GateOption) []Entry {
	s.rebirth = &opt
	s.seen = s.Lineage()
	s.closeRecord(EndingReborn)
	s.memory = s.after.Stats()[content.StatMemory]
	s.incoming, s.forced, s.from = nil, "", s.after.realm.Name
	if s.gate.Forced {
		if s.forced = s.after.forcedImprint(); s.forced != "" {
			s.incoming = append(s.incoming, s.forced)
		}
	}
	for _, im := range append(append(append([]string{s.after.realm.Imprint, opt.Imprint}, s.after.bought...), s.after.earned...), s.waiting...) {
		if im != "" && !slices.Contains(s.incoming, im) {
			s.incoming = append(s.incoming, im)
		}
	}
	s.waiting = nil
	forced := s.gate.Forced
	s.gate = nil
	entry := []Entry{{EventID: "gate", Title: opt.Label, Text: opt.CostText}}
	if s.after.cosmo.Potion != nil {
		if forced {
			s.memory = 0 // the potion is forced down a Soul that has no choice
		} else {
			s.stage = StagePotion
			return entry
		}
	}
	s.takeImprints()
	return entry
}

// takePotion answers the potion scene: drinking wipes the memory, refusing keeps it (at least the
// Cosmology's floor of it) and brings the Imprint that is its cost.
func (s *Soul) takePotion(id string) ([]Entry, error) {
	p := s.after.cosmo.Potion
	var text string
	switch id {
	case ChoiceDrink:
		s.memory, text = 0, p.Drink.Text
	case ChoiceRefuse:
		s.memory, text = max(s.memory, p.Refuse.Memory), p.Refuse.Text
		s.incoming = append([]string{p.Refuse.Imprint}, s.incoming...)
		s.forced = p.Refuse.Imprint // the cost cannot be refused at a full Imprint drop: keeping the memory is never free
	default:
		return nil, fmt.Errorf("choice %q does not belong to the potion scene", id)
	}
	s.takeImprints()
	return []Entry{{EventID: "potion", Title: p.Title, Text: text}}, nil
}

// takeImprints takes the waiting Imprints one by one; a fourth stops at the drop-one choice.
func (s *Soul) takeImprints() {
	if s.absorbImprints() {
		s.reborn()
	}
}

// absorbImprints takes the incoming Imprints; it reports false when a fourth one waits for the drop-one choice.
func (s *Soul) absorbImprints() bool {
	for len(s.incoming) > 0 {
		id := s.incoming[0]
		im := s.c.Afterlife.Imprint(id)
		if i := slices.IndexFunc(s.imprints, func(h HeldImprint) bool { return h.ID == id }); i >= 0 {
			s.imprints[i].Left = im.Lives // already held: it is renewed, not doubled
		} else if len(s.imprints) < content.MaxImprints {
			s.hold(im)
		} else {
			s.stage = StageImprint
			return false
		}
		s.incoming = s.incoming[1:]
	}
	return true
}

func (s *Soul) hold(im *content.Imprint) {
	s.imprints = append(s.imprints, HeldImprint{ID: im.ID, Left: im.Lives, From: s.from, Life: s.lives})
	if im.WipeMemory {
		s.memory = 0
	}
}

func (s *Soul) dropImprint(id string) ([]Entry, error) {
	arriving := s.c.Afterlife.Imprint(s.incoming[0])
	if id == arriving.ID { // refusing the new one
		if id == s.forced {
			return nil, fmt.Errorf("imprint %q is a cost that cannot be refused (second death, refused soup): drop another", id)
		}
		s.incoming = s.incoming[1:]
	} else if i := slices.IndexFunc(s.imprints, func(h HeldImprint) bool { return h.ID == id }); i >= 0 {
		s.imprints = slices.Delete(s.imprints, i, i+1)
		s.hold(arriving)
		s.incoming = s.incoming[1:]
	} else {
		return nil, fmt.Errorf("imprint %q is not held and is not the arriving one", id)
	}
	dropped := s.c.Afterlife.Imprint(id)
	if s.rebirth != nil && s.rebirth.ID == kalpaRebirth { // a crossing: the new Kalpa's scene still comes first
		if s.absorbImprints() {
			s.stage = StageKalpa
		}
	} else {
		s.takeImprints()
	}
	return []Entry{{EventID: "imprint", Title: dropped.Name, Text: dropped.Text}}, nil
}

// reborn starts the next Life inside the option taken: the year and Territory are drawn within the
// option's era and Territories, and the Imprints and the option's cost shape the start.
func (s *Soul) reborn() {
	opt := s.rebirth
	var b Birth
	m := Mods{Stats: map[string]int{}, Skills: map[string]int{}}
	if opt.ID == content.LineageGateID && s.heir != nil { // born into the lineage: its place, in its own time
		b = Birth{Year: min(max(s.heir.Year, s.c.World.From), s.c.World.To), Territory: s.heir.Territory}
		m.family = s.heir.Family
	} else {
		b.Year = opt.Years[0] + s.grng.IntN(opt.Years[1]-opt.Years[0]+1)
		if len(opt.Territories) > 0 {
			b.Territory = opt.Territories[s.grng.IntN(len(opt.Territories))]
		}
	}
	imprintMods(s.c, s.imprints, &m)
	if opt.ID != content.LineageGateID || s.heir == nil {
		m.family.IncomeFifth = opt.IncomeFifth
	}
	m.Money += opt.Start.Money
	for k, v := range opt.Start.Stats {
		m.Stats[k] += v
	}
	for k, v := range opt.Skills {
		m.Skills[k] += v
	}
	m.Standing, m.Temperament, m.Gifts = opt.Standing, opt.Temperament, opt.Gifts
	m.Residence, m.ParentWork = opt.Residence, opt.ParentWork
	m.Memory, m.Familiar = s.memory, len(s.kin)
	m.Kalpa, m.WorldSeed = s.kalpa, s.seed
	if s.after != nil {
		if s.cardsSeen == nil {
			s.cardsSeen = map[string]bool{}
		}
		s.after.markSeen(s.cardsSeen)
	}
	m.seen = maps.Clone(s.cardsSeen)
	m.FamiliarAge = s.familiarAge(s.lives + 1) // the Life about to start
	m.Gentle = s.gentle
	m.Karma, m.LifeNo = carriedKarma(s.c, s.life.karma, s.lives+1), s.lives+1
	if s.life.kalpa == s.kalpa { // a Kalpa crossing draws a new World Line: the Shifts stay behind
		m.Shifts = s.life.Shifts()
	}

	l, err := StartWith(s.c, LifeSeed(s.seed, s.lives+1), b, m)
	if err != nil { // the content linter guarantees a valid era and Territories
		panic(fmt.Sprintf("rebirth option %q: %v", opt.ID, err))
	}
	if s.after != nil && len(s.records) > 0 {
		// The potion scene can add a Deed after the Gate closed the Chronicle record.
		s.records[len(s.records)-1].AfterlifeDeeds = s.after.Deeds()
	}
	s.lives++
	s.life, s.after, s.verdict, s.rebirth, s.grng = l, nil, nil, nil, nil
	s.stage = StageLife
	s.trace, s.taken = nil, nil
	s.wireTrace()
}

// leaveEnd answers the End of the Three Worlds scene. Crossing turns the Kalpa: the counter goes up, the
// timeline restarts at its first year (the new Life is born then) under a new World Line, and the Soul takes the
// Kalpa-crosser Imprint and keeps some past-life memory. Abiding leaves the Cycle for good, the exit that only
// opens now, and closes the Soul into the Chronicle.
//
// kalpaRebirth is the rebirth option of a Kalpa crossing (the first year of the timeline).
const kalpaRebirth = "kalpa"

func (s *Soul) leaveEnd(id string) ([]Entry, error) {
	e := &s.c.Afterlife.EndOfWorlds
	switch id {
	case ChoiceAbide:
		s.stage = StageAbiding
		s.closeRecord(EndingAbiding)
		return []Entry{{EventID: EndOfWorldsEvent, Title: e.Title, Text: e.Abide.Text}}, nil
	case ChoiceCross:
		s.closeRecord(EndingKalpa)
		s.memory = max(s.memory, e.Memory)
		s.kalpa++
		s.heir = nil
		s.grng = newRand(mix(s.seed, s.lives-1, 3))
		s.rebirth = &content.GateOption{ID: kalpaRebirth, Years: [2]int{s.c.World.From, s.c.World.From}}
		s.incoming, s.forced, s.from = []string{e.Imprint}, "", e.Title
		if s.after != nil && !s.life.endFired { // the End met in an Afterlife: its quests' rewards come along
			s.incoming = append(s.incoming, s.after.earned...)
		}
		s.incoming, s.waiting = append(s.incoming, s.waiting...), nil
		if s.absorbImprints() {
			s.stage = StageKalpa // the scene of the new Kalpa; the Life starts when it is answered
		}
		return []Entry{}, nil
	}
	return nil, fmt.Errorf("choice %q does not belong to the End of the Three Worlds", id)
}
