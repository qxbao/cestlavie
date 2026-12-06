package engine

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"cestlavie/server/content"
)

// Abiding is the Status of an Afterlife whose Soul Abided on the throne: it left the Cycle for good.
const Abiding Status = "abiding"

// EndOfWorldsEvent is the Entry event id of the End of the Three Worlds.
const EndOfWorldsEvent = "end_of_worlds"

// Scenes a Decision can be besides an event card or a stage scene of the Soul.
const (
	SceneQuest    = "quest"    // a step of a quest line
	SceneCrossing = "crossing" // a scene of the mortal world
)

// Quest states.
const (
	QuestActive    = "active"
	QuestDone      = "done"
	QuestAbandoned = "abandoned" // its crossing could not happen: the mortal world is out of reach
)

// deathInfo is what the Afterlife keeps of the Life that ended: the mortal clock starts at its death year.
type deathInfo struct {
	year      int
	faith     string
	standing  string
	terr      *content.Territory
	worldLine worldLine
	figures   []Figure
	facts     map[string]string // the dead Life's facts, readable by Afterlife cards
	origin    string            // the Territory the Life was born in
	age       int               // the age it died at
	cause     string            // its cause of death
}

// afterIn is what a Soul brings into an Afterlife.
type afterIn struct {
	role     *content.Role
	death    deathInfo
	endSeen  bool
	familiar int             // kin Souls on the account (recorded input)
	seen     map[string]bool // card ids the Soul met in earlier Lives and Afterlives (drawn less often)
}

// questState is the persistent state of one quest. It is rebuilt by replaying the action log.
type questState struct {
	imprint string // the Imprint whose Hidden line this is ("" for a Role's quest, ADR 0030)
	q       *content.Quest
	step    string   // the step waiting to be played (while active)
	done    []string // the steps played, in order
	state   string
}

// questPending is the quest step or crossing waiting for an answer.
type questPending struct {
	watch    []string // the answers a watching scene offered (st and step are nil then)
	st       *questState
	step     *content.QuestStep
	crossing *content.Crossing // nil in a plain step
	choices  []content.QuestChoice
	decision *Decision
}

// MortalView is where and when a crossing happens: the mortal world on the mortal clock.
type MortalView struct {
	Year          int     `json:"year"`
	Territory     string  `json:"territory"`
	TerritoryName string  `json:"territory_name"`
	PolityName    string  `json:"polity_name"`
	Figure        *Figure `json:"figure,omitempty"` // a living Figure of the dead Life, at the age it has now
}

// RoleView is the Role the Soul holds and its rank.
type RoleView struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Rank     string   `json:"rank"`
	RankName string   `json:"rank_name"`
	RankNo   int      `json:"rank_no"` // 1 = bottom
	Ranks    int      `json:"ranks"`
	Reigning bool     `json:"reigning"` // at the top of the ladder
	Travel   []string `json:"travel"`   // the travel rights of the rank
}

// QuestLog is one line of the quest log.
type QuestLog struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	State   string   `json:"state"`
	Played  []string `json:"played"`            // titles of the steps played
	Current string   `json:"current,omitempty"` // title of the step waiting
}

// Role returns the Afterlife Role the Soul holds and its rank (nil without a Role).
func (a *Afterlife) Role() *RoleView {
	if a.role == nil {
		return nil
	}
	k := &a.role.Ranks[a.rank]
	return &RoleView{
		ID: a.role.ID, Name: a.role.Name, Rank: k.ID, RankName: k.Name, RankNo: a.rank + 1,
		Ranks: len(a.role.Ranks), Reigning: a.role.Top(a.rank), Travel: slices.Clone(k.Travel),
	}
}

// Quests returns the quest log: every quest started, in order.
func (a *Afterlife) Quests() []QuestLog {
	out := make([]QuestLog, 0, len(a.quests))
	for _, st := range a.quests {
		l := QuestLog{ID: st.q.ID, Name: st.q.Name, State: st.state, Played: []string{}}
		for _, id := range st.done {
			l.Played = append(l.Played, st.q.Step(id).Title)
		}
		if st.state == QuestActive {
			l.Current = st.q.Step(st.step).Title
		}
		out = append(out, l)
	}
	return out
}

// MortalYear is the year the mortal world is in: the death year plus the years spent in the Afterlife.
func (a *Afterlife) MortalYear() int { return a.death.year + a.year }

// Mortal returns where and when the mortal world is now (no Figure).
func (a *Afterlife) Mortal() MortalView {
	y := a.MortalYear()
	t := a.death.terr
	return MortalView{Year: y, Territory: t.ID, TerritoryName: t.NameAt(y), PolityName: t.PolityAt(y).NameVI}
}

// CanCross reports why the Soul cannot cross into the mortal world now (nil if it can): the Role's rank
// holds no mortal travel right, or the mortal clock is past the last timeline year.
func (a *Afterlife) CanCross() error {
	switch {
	case a.role == nil || !a.role.Ranks[a.rank].Can(content.TravelMortal):
		return fmt.Errorf("the Soul holds no travel right into the mortal world")
	case a.MortalYear() > a.c.World.To:
		return fmt.Errorf("the mortal world is past its last year %d", a.c.World.To)
	}
	return nil
}

// allPursuits lists the Pursuits of the Realm followed by those of the Soul's rank.
func (a *Afterlife) allPursuits() []*content.RealmPursuit {
	var out []*content.RealmPursuit
	for i := range a.realm.Pursuits {
		out = append(out, &a.realm.Pursuits[i])
	}
	if a.ly != nil {
		out = append(out, a.watchPursuit())
	}
	if a.role != nil {
		k := &a.role.Ranks[a.rank]
		for i := range k.Pursuits {
			out = append(out, &k.Pursuits[i])
		}
	}
	return out
}

// pursuit looks a Pursuit up among those the Soul can see (nil if unknown).
func (a *Afterlife) pursuit(id string) *content.RealmPursuit {
	for _, p := range a.allPursuits() {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// available reports whether the Soul can take the Pursuit now: its condition holds.
func (a *Afterlife) available(p *content.RealmPursuit) bool {
	if p.ID == content.WatchPursuit {
		return a.canWatch()
	}
	return p.Available(a.env())
}

// rankYear applies the growth of the rank for one year.
func (a *Afterlife) rankYear() int64 {
	if a.role == nil {
		return 0
	}
	k := &a.role.Ranks[a.rank]
	for _, s := range sortedKeys(k.Growth) {
		a.apply(s, k.Growth[s])
	}
	if m := a.cosmo.Money; m != nil {
		return a.earn(m.RolePay, a.rank+1)
	}
	return 0
}

// climb promotes or demotes the Soul by one rank when the conditions hold, and rolls the threat to a
// reign. It reports whether the reign ended in an overthrow (the Afterlife is then over).
func (a *Afterlife) climb(y *Year) bool {
	if a.role == nil {
		return false
	}
	env := a.env()
	k := &a.role.Ranks[a.rank]
	switch {
	case !a.role.Top(a.rank) && k.Climbs(env) && !a.role.Ranks[a.rank+1].Falls(env):
		a.rank++
		a.enterRank(y, "rank_up")
		return false // a new reign is not toppled the year it starts
	case a.rank > 0 && k.Falls(env):
		a.rank--
		a.enterRank(y, "rank_down")
		return false
	}
	if o := &a.role.Reign.Overthrow; a.role.Top(a.rank) && o.Threatens(env) && a.rng.Float64() < o.Chance {
		a.overthrown, a.status = true, Dead
		y.Entries = append(y.Entries, Entry{EventID: "overthrow", Title: a.role.Name, Text: o.Text})
		return true
	}
	return false
}

func (a *Afterlife) enterRank(y *Year, event string) {
	k := &a.role.Ranks[a.rank]
	a.peak = max(a.peak, a.rank+1)
	text := k.Text
	if t := a.c.Afterlife.Texts.RankDown; event == "rank_down" && t != "" { // a demotion says so before the rank's description
		text = fmt.Sprintf(t, k.Name) + " " + k.Text
	}
	y.Entries = append(y.Entries, Entry{EventID: event, Title: k.Name, Text: text})
	a.queueMilestone(content.MilestoneRankPrefix + a.role.ID + "_" + k.ID)
	if a.role.Top(a.rank) {
		y.Entries = append(y.Entries, Entry{EventID: "reign", Title: a.role.Name, Text: a.role.Reign.Text})
	}
}

// forcedImprint is the mark of the forced Rebirth Gate the Afterlife ended in: the second death's, or the
// fall of an overthrown ruler's (content-defined, possibly none); a Gate forced after declined Offers leaves none.
func (a *Afterlife) forcedImprint() string {
	if a.expelled {
		return ""
	}
	if a.overthrown {
		return a.role.Reign.Overthrow.Imprint
	}
	return a.cosmo.SecondDeathImprint
}

// questCard plays the quest line for the year: it starts the first quest that opens (one at a time) and
// raises the card of the step waiting. It reports whether a card is now pending (the year is sealed).
func (a *Afterlife) questCard(y *Year) bool {
	if a.errand { // away on an errand: the quests wait until the Soul is home
		return false
	}
	started := func(q *content.Quest) bool {
		return slices.ContainsFunc(a.quests, func(s *questState) bool { return s.q == q })
	}
	var st *questState
	if i := slices.IndexFunc(a.quests, func(s *questState) bool { return s.state == QuestActive }); i >= 0 {
		if st = a.quests[i]; st.imprint == "" && a.role == nil {
			return false
		}
	} else if a.role != nil || a.heldQuests() {
		env := a.env()
		if a.role != nil {
			rank := a.role.Ranks[a.rank].ID
			for i := range a.role.Quests {
				if q := &a.role.Quests[i]; !started(q) && q.Open(rank, env) {
					st = &questState{q: q, step: q.Steps[0].ID, state: QuestActive}
					break
				}
			}
		}
		for _, id := range a.held { // the Hidden lines of the Imprints held, once no Role quest opens (ADR 0030)
			im := a.c.Afterlife.Imprint(id)
			for i := 0; st == nil && im != nil && i < len(im.Quests); i++ {
				if q := &im.Quests[i]; !started(q) && q.Open("", env) {
					st = &questState{q: q, step: q.Steps[0].ID, state: QuestActive, imprint: id}
				}
			}
		}
		if st != nil {
			a.quests = append(a.quests, st)
		}
	}
	if st == nil {
		return false
	}
	step := st.q.Step(st.step)
	qp := &questPending{st: st, step: step, choices: step.Choices}
	d := &Decision{EventID: "quest:" + st.q.ID + ":" + step.ID, Title: step.Title, Text: step.Text, Scene: SceneQuest, Picture: a.picture(step.Scene)}
	if step.Crossing != "" {
		cr := a.role.Crossing(step.Crossing)
		if a.MortalYear() > a.c.World.To {
			// The mortal world is gone for good: the quest can never be finished.
			st.state = QuestAbandoned
			y.Entries = append(y.Entries, Entry{EventID: "crossing:" + cr.ID, Title: cr.Title, Text: cr.RefusedText})
			return false
		}
		if a.CanCross() != nil {
			// The rank lost its mortal travel right (e.g. a demotion): the quest waits, still active,
			// and resumes once the Soul is promoted back.
			return false
		}
		qp.crossing, qp.choices = cr, cr.Choices
		m := a.Mortal()
		text := cr.Text
		if f := a.mortalFigure(cr); f != nil {
			m.Figure, text = f, strings.NewReplacer("{name}", f.Name, "{age}", strconv.Itoa(f.Age)).Replace(cr.FigureText)
		}
		text = strings.NewReplacer("{year}", strconv.Itoa(m.Year), "{territory}", m.TerritoryName, "{polity}", m.PolityName).Replace(text)
		d = &Decision{EventID: "crossing:" + cr.ID, Title: cr.Title, Text: text, Scene: SceneCrossing, Mortal: &m,
			Picture: a.crossingPicture(m, append(slices.Clone(step.Scene), cr.Scene...))}
	}
	for _, c := range qp.choices {
		own := make(map[string]int, len(c.Effects))
		for k, v := range c.Effects {
			if _, ok := a.stats[k]; ok {
				own[k] = v
			}
		}
		d.Choices = append(d.Choices, ChoiceOption{ID: c.ID, Label: c.Label, Effects: effectsHints(content.Effects{Stats: own})})
	}
	d.Order = displayOrder(a.seed, a.year, d.EventID, len(d.Choices))
	qp.decision = d
	a.qp, a.status = qp, Deciding
	y.Decision = d
	a.seal(y)
	a.cur = y
	return true
}

// heldQuests reports whether an Imprint the Soul holds has quest lines.
func (a *Afterlife) heldQuests() bool {
	return slices.ContainsFunc(a.held, func(id string) bool { im := a.c.Afterlife.Imprint(id); return im != nil && len(im.Quests) > 0 })
}

// mortalFigure picks the first Figure of the dead Life, among the roles the crossing meets, that is still
// alive on the mortal clock: it aged as many years as the Afterlife has run and survived each of them by
// its Territory's mortality tables, or until a last illness it had at the Life's death ends. The Figure returned
// carries the age it has now.
func (a *Afterlife) mortalFigure(cr *content.Crossing) *Figure {
	abroad := a.death.terr != nil && a.death.terr.ID != a.death.origin
	for i, f := range a.death.figures {
		if !f.Alive || !slices.Contains(cr.FigureRoles, f.Role) {
			continue
		}
		if abroad && f.Apart {
			continue // the scene is where the Life died abroad; kin who stayed home are not there (2026-11-30 playtest)
		}
		// Kin the lineage follows (descendants, the spouse, old enemies) live and die there: the scene reads that
		// record, so no one the ledger told dead comes back (2026-12-01 playtest: a granddaughter reported dead in
		// year 35 lit incense in a crossing of year 38).
		if m, ok := a.lineageMember(f); ok {
			if m.Alive {
				return &m
			}
			continue
		}
		// The others age on a stream of their own, so every crossing tells the same fate.
		r := newRand(mix(a.seed, i, 0x6d6f7274616c))
		alive := true
		for y := 1; y <= a.year && alive; y++ {
			f.Age++
			alive = r.Float64() >= a.death.terr.At(a.death.year+y).Mortality.Q(f.Age)
			if f.IllUntil > 0 { // a last illness begun in the Life ends when it was due
				alive = a.death.year+y < f.IllUntil
			}
		}
		if alive {
			return &f
		}
	}
	return nil
}

// lineageMember finds a Figure of the dead Life in the lineage, which carries it on with its own age and fate.
func (a *Afterlife) lineageMember(f Figure) (Figure, bool) {
	if a.ly == nil {
		return Figure{}, false
	}
	for _, m := range a.ly.members {
		if m.Role == f.Role && m.Name == f.Name && m.Generation <= 1 {
			return m, true
		}
	}
	return Figure{}, false
}

// chooseQuest answers the pending quest step or crossing: its effects apply and the quest moves on.
func (a *Afterlife) chooseQuest(id string) ([]Entry, error) {
	qp := a.qp
	if qp.watch != nil || qp.decision.EventID == "watch" {
		return a.chooseWatch(id)
	}
	i := slices.IndexFunc(qp.choices, func(c content.QuestChoice) bool { return c.ID == id })
	if i < 0 {
		return nil, fmt.Errorf("choice %q does not belong to %q", id, qp.decision.EventID)
	}
	ch := qp.choices[i]
	e := Entry{EventID: qp.decision.EventID, Title: qp.decision.Title, Text: ch.Text}
	for _, s := range sortedKeys(ch.Effects) {
		// A quest shared by every Cosmology names each one's stat (merit, grace, punya…); the Soul keeps and is
		// told only its own (playtest 2026-12-01: a Buddhist read "grace+1, mitzvah+1").
		if _, ok := a.stats[s]; !ok {
			continue
		}
		a.apply(s, ch.Effects[s])
		e.Effects = append(e.Effects, Effect{Stat: s, Delta: ch.Effects[s]})
	}
	if ch.Imprint != "" && !slices.Contains(a.earned, ch.Imprint) {
		a.earned = append(a.earned, ch.Imprint)
	}
	next := ch.Next
	if qp.crossing != nil {
		next = qp.step.Next
	}
	st := qp.st
	st.done = append(st.done, qp.step.ID)
	if next == "" {
		st.state = QuestDone
	} else {
		st.step = next
	}
	a.qp, a.cur = nil, nil
	a.status = Running
	return []Entry{e}, nil
}
