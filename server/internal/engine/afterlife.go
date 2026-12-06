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

// AtGate is the Status of an Afterlife whose Soul opened the Rebirth Gate: the Soul decides what comes next.
// An Afterlife whose Status is Dead had its second death.
const AtGate Status = "gate"

// AtEnd is the Status of an Afterlife whose mortal time reached the End of the Three Worlds: the Soul meets the End scene.
const AtEnd Status = "end"

// Afterlife is the second mode of the engine: the Realm's own time on the same clock, Cosmology-specific
// stats plus the shared past-life memory, Realm Pursuits, inhabitants as Figures and Realm events. It
// shares Advance/Choose/SetPursuit with Life; a Soul chains Lives and Afterlives (see Soul).
type Afterlife struct {
	rec      *[]Year // the Soul's trace of played years, when it keeps one
	c        *content.Bundle
	seed     uint64 // mixed into the crossing scene draw
	rng      *rand.Rand
	cosmo    *content.Cosmology
	realm    *content.Realm
	year     int // years spent in the Afterlife so far
	stats    map[string]int
	main     string // Realm Pursuit ids
	second   string
	figures  []Figure
	figDirty bool
	status   Status
	used     map[string]bool
	queue    []string
	pending  *content.Event
	cur      *Year
	started  bool
	money    int64
	spent    map[string]bool
	deeds    []Deed

	// Afterlife Roles and the mortal clock (see role.go).
	role       *content.Role // nil when no Role's entry condition held at Judgment
	rank       int
	quests     []*questState // in the order they started
	qp         *questPending // the quest step or crossing waiting for an answer
	death      deathInfo
	endSeen    bool // the End of the Three Worlds already happened for this Life or Afterlife
	overthrown bool // the reign ended in an overthrow: the forced rebirth carries no second-death mark

	// The living world the dead Life left (see lineage.go) and what it feeds the Soul.
	ly          *lineage
	livingDirty bool
	starving    bool
	familiar    int      // the player's other Souls, as recorded input (Anomalies read it)
	visited     []string // the Realms the Soul has been in, in order

	// The ledger (see afterlife_ledger.go): the Afterlife year the Soul entered its Realm, and the year each Moment was last drawn.
	realmSince int
	momentLast map[string]int

	seenBefore map[string]bool // card ids the Soul met in earlier Lives and Afterlives (repetition control)

	// Sentences and Offers (offers.go, ADR 0022).
	offer      *offerPending
	offerLast  map[string]int // the Afterlife year each Offer was last made, by key
	hasten     string         // the key of an Offer a spend brings at once
	refusals   int            // declined rebirth Offers that count toward the forced Gate
	expelled   bool           // the Gate was forced after too many declines: no second-death mark
	errand     bool           // a rank's Offer took the Soul away from its Role's Realm
	deferUntil int            // a bribe holds the Sentences off until this Afterlife year
	held       []string       // the Imprints the Soul holds (a cleanse spend drops one)
	bought     []string       // Imprints bought at the Rebirth Gate, taken with the option
	earned     []string       // Imprints quest answers gave, taken at the Gate (ADR 0030)
	peak       int            // the highest rank number reached in the Role (0 without one)
}

func startAfterlife(c *content.Bundle, seed uint64, realmID string, memory int, in afterIn) *Afterlife {
	r := c.Afterlife.Realm(realmID)
	co := c.Afterlife.Cosmology(r.Cosmology)
	a := &Afterlife{
		c: c, seed: seed, rng: newRand(seed), cosmo: co, realm: r, status: Running,
		stats: map[string]int{content.StatMemory: clamp100(memory)}, used: map[string]bool{}, offerLast: map[string]int{},
		main: r.DefaultPursuit().ID,
		role: in.role, death: in.death, endSeen: in.endSeen, familiar: in.familiar, visited: []string{r.ID}, seenBefore: in.seen,
	}
	a.stats[content.StatVeneration] = 0
	if in.death.terr != nil {
		a.ly = newLineage(seed, in.death)
	}
	for _, s := range co.Stats {
		a.stats[s.ID] = s.Start
	}
	a.syncDepth()
	a.queueMilestone(content.MilestoneArrivePrefix + r.ID)
	return a
}

// Realm returns the Realm the Soul is in.
func (a *Afterlife) Realm() *content.Realm { return a.realm }

// Cosmology returns the Cosmology of the Realm.
func (a *Afterlife) Cosmology() *content.Cosmology { return a.cosmo }

// Stats returns a copy of the Cosmology stats (the shared memory stat included).
func (a *Afterlife) Stats() map[string]int { return maps.Clone(a.stats) }

// Year returns the years spent in the Afterlife so far.
func (a *Afterlife) Year() int { return a.year }

// Status returns Running, Deciding (an event card or an Offer is pending), AtGate, Abiding, AtEnd or Dead (the second
// death, an overthrow, or a rebirth Offer declined too often).
func (a *Afterlife) Status() Status { return a.status }

// Pursuit returns the ids of the main and the secondary Realm Pursuit ("" if none).
func (a *Afterlife) Pursuit() (main, second string) { return a.main, a.second }

// Figures returns a copy of the roster of inhabitants and faction members met.
func (a *Afterlife) Figures() []Figure { return slices.Clone(a.figures) }

// Pending returns the pending event card (nil if none).
func (a *Afterlife) Pending() *Decision {
	if a.offer != nil {
		return a.offer.decision
	}
	if a.qp != nil {
		return a.qp.decision
	}
	if a.pending == nil {
		return nil
	}
	return a.decisionOf(a.pending)
}

func (a *Afterlife) env() content.Env {
	env := content.Env{Imprint: heldImprints(a.held), Year: a.year, Age: a.year, Realm: a.realm.ID, Soul: a.stats, Familiar: a.familiar, Facts: a.c.FactEnv(a.death.facts),
		Origin: a.death.origin, DeathAge: a.death.age, DeathCause: a.death.cause}
	if a.death.terr != nil {
		env.Territory = a.death.terr.ID
	}
	if a.role != nil {
		env.Role, env.Rank = a.role.ID, a.role.Ranks[a.rank].ID
		a.peak = max(a.peak, a.rank+1)
	}
	env.Peak = a.peak
	for _, st := range a.quests {
		if st.state == QuestDone && st.imprint == "" { // a Role's rungs count only its own quests
			env.Quests++
		}
	}
	if a.ly != nil {
		_, env.Remembered, _ = a.ly.yield(&a.c.Afterlife.Cycle.Veneration, a.death.faith)
	}
	return env
}

// Pursuits lists the Pursuits of the Realm and of the Soul's rank with their availability now, each described
// for the picker: the line, what counts, the group (the Realm, or the Role for a rank's own) and, while shut,
// the reason.
func (a *Afterlife) Pursuits() []PursuitInfo {
	all := a.allPursuits()
	out := make([]PursuitInfo, 0, len(all))
	for _, p := range all {
		info := a.describe(p)
		info.Group = a.pursuitGroup(p)
		info.Available = a.available(p)
		if !info.Available {
			info.LockedReason = a.lockedReason(p)
		}
		out = append(out, info)
	}
	return out
}

// pursuitGroup names the group a Pursuit is listed under: the Realm, watching the living, or the Role's own.
func (a *Afterlife) pursuitGroup(p *content.RealmPursuit) string {
	switch {
	case p.ID == content.WatchPursuit:
		return a.c.Afterlife.Cycle.Watch.Group
	case slices.ContainsFunc(a.realm.Pursuits, func(q content.RealmPursuit) bool { return q.ID == p.ID }):
		return a.realm.Name
	case a.role != nil:
		return a.role.Name
	}
	return a.realm.Name
}

// describe fills the id, name, line and "what counts" of a Realm Pursuit: the content's own summary, or one
// derived from what it grows.
func (a *Afterlife) describe(p *content.RealmPursuit) PursuitInfo {
	info := PursuitInfo{ID: p.ID, Name: p.Name, Summary: p.Summary}
	cosmo := a.cosmo
	if p.ID == content.WatchPursuit {
		info.Summary = a.c.Afterlife.Cycle.Watch.Summary
		info.Matters = "Phụng tự"
		return info
	}
	var up, down, all []string
	for _, s := range sortedKeys(p.Growth) {
		all = append(all, cosmo.StatName(s))
		if p.Growth[s] > 0 {
			up = append(up, cosmo.StatName(s))
		} else if p.Growth[s] < 0 {
			down = append(down, cosmo.StatName(s))
		}
	}
	info.Matters = strings.Join(all, ", ")
	if info.Summary == "" {
		info.Summary = growthLine(up, down)
	}
	return info
}

// growthLine is the derived one-liner of a Pursuit that only changes stats.
func growthLine(up, down []string) string {
	switch {
	case len(up) > 0 && len(down) > 0:
		return "Tăng " + strings.Join(up, ", ") + "; giảm " + strings.Join(down, ", ") + "."
	case len(up) > 0:
		return "Tăng " + strings.Join(up, ", ") + "."
	case len(down) > 0:
		return "Giảm " + strings.Join(down, ", ") + "."
	}
	return "Sống qua ngày, không đổi gì nhiều."
}

// lockedReason says why the Soul cannot take the Pursuit now.
func (a *Afterlife) lockedReason(p *content.RealmPursuit) string {
	switch {
	case p.ID == content.WatchPursuit:
		w := &a.c.Afterlife.Cycle.Watch // the line names the Veneration a blessing or a haunting costs
		return strings.ReplaceAll(w.Locked, "{n}", strconv.Itoa(min(w.Bless.Cost, w.Haunt.Cost)))
	case !p.Available(a.env()):
		if p.Locked != "" {
			return p.Locked
		}
		if r := a.cosmo.Requirement(p.When); r != "" {
			return "Cần " + r
		}
	}
	return "Chưa đủ điều kiện"
}

func (a *Afterlife) openPursuits() []string {
	var out []string
	for _, p := range a.Pursuits() {
		if p.Available {
			out = append(out, p.ID)
		}
	}
	return out
}

// Grade sums the Afterlife up as its Record's grade (ADR 0022): the Cosmology's conditions over the Soul now.
func (a *Afterlife) Grade() string { return a.cosmo.Grades.Of(a.env()) }

// GateOptions returns the options a chosen Rebirth Gate of that grade offers: those the Soul qualifies for whose
// grade is at most the Record's, the highest grades first (content order within a grade), as many as the grade
// allows.
func (a *Afterlife) GateOptions(grade string) []content.GateOption {
	out := a.gateEligible(grade)
	slices.SortStableFunc(out, func(x, y content.GateOption) int {
		return content.GradeRank(y.Grade) - content.GradeRank(x.Grade)
	})
	n := min(len(out), content.GradeOptions[grade])
	kept := out[:n:n]
	// A Soul always keeps one way home: if the cut dropped every option born in its origin Territory while one is
	// eligible, the best such option (highest grade, content order) takes the last slot. Deterministic: the order
	// is the sorted list's, so the same Soul always sees the same options.
	if n > 0 && !slices.ContainsFunc(kept, a.fromOrigin) {
		if i := slices.IndexFunc(out[n:], a.fromOrigin); i >= 0 {
			kept = slices.Clone(kept)
			kept[n-1] = out[n+i]
		}
	}
	return kept
}

// fromOrigin reports whether the option's Territories include the Soul's origin Territory.
func (a *Afterlife) fromOrigin(o content.GateOption) bool {
	return a.death.origin != "" && slices.Contains(o.Territories, a.death.origin)
}

// gateEligible lists, in content order, every option the Soul qualifies for at that grade.
func (a *Afterlife) gateEligible(grade string) []content.GateOption {
	env := a.env()
	var out []content.GateOption
	var opts []content.GateOption
	for _, id := range a.held { // the options a held Imprint opens come before the Realm's own (ADR 0022)
		opts = append(opts, a.c.Afterlife.Imprint(id).GateOptions...)
	}
	for _, o := range append(opts, a.realm.Gate...) {
		if content.GradeRank(o.Grade) <= content.GradeRank(grade) && o.Eligible(env) {
			out = append(out, o)
		}
	}
	return out
}

// stretch caps the years one Advance simulates: unlike a Life, an Afterlife may go on without an event
// card, so the client asks again when it has played the stretch.
const stretch = 30

// Advance simulates year after year until an event card, the Rebirth Gate or the second death (or until
// `stretch` years have run), and returns the years run. Called while a card is pending, it returns that same card without advancing.
func (a *Afterlife) Advance() []Year {
	return a.advance(false)
}

func (a *Afterlife) advance(quoteSpending bool) []Year {
	switch a.status {
	case Dead, AtGate, Abiding, AtEnd:
		return nil
	case Deciding:
		y := *a.cur
		y.AfterlifeMoney = a.money
		y.Realm = a.Stats()
		if quoteSpending {
			y.AfterlifeSpending = a.moneyOptions(StageAfterlife, nil)
		}
		return []Year{y}
	}
	var out []Year
	for a.status == Running && len(out) < stretch {
		y := a.step()
		if quoteSpending {
			y.AfterlifeSpending = a.moneyOptions(StageAfterlife, nil)
		}
		out = append(out, y)
	}
	return out
}

// Choose applies a choice to the pending event card.
func (a *Afterlife) Choose(choiceID string) ([]Entry, error) {
	if a.status != Deciding {
		return nil, fmt.Errorf("no pending decision card (status %s)", a.status)
	}
	if a.offer != nil {
		return a.chooseOffer(choiceID)
	}
	if a.qp != nil {
		return a.chooseQuest(choiceID)
	}
	var ch *content.Choice
	for i := range a.pending.Choices {
		if a.pending.Choices[i].ID == choiceID {
			ch = &a.pending.Choices[i]
		}
	}
	if ch == nil {
		return nil, fmt.Errorf("choice %q does not belong to card %q", choiceID, a.pending.ID)
	}
	e := a.resolve(a.pending.ID, "", ch.Outcomes, true)
	a.pending, a.cur = nil, nil
	a.status = Running
	return []Entry{e}, nil
}

// SetPursuit changes the main and secondary Realm Pursuit while the player looks at `year` (a year of
// the Afterlife): it is simulated through that year and the change applies from the next one.
func (a *Afterlife) SetPursuit(year int, main, second string) error {
	if a.over() {
		return fmt.Errorf("the Afterlife has moved on")
	}
	if year < a.year {
		return fmt.Errorf("year %d is already behind the Afterlife (now %d)", year, a.year)
	}
	for a.status == Running && a.year < year {
		a.step()
	}
	switch {
	case a.over():
		return fmt.Errorf("the Afterlife moved on before year %d", year)
	case a.status == Deciding && a.year < year:
		return fmt.Errorf("a decision card at year %d must be answered first", a.year)
	}
	pm := a.pursuit(main)
	if pm == nil || !a.available(pm) {
		return fmt.Errorf("Pursuit %q is not available", main)
	}
	if second != "" {
		ps := a.pursuit(second)
		if ps == nil || !a.available(ps) || second == main {
			return fmt.Errorf("Pursuit %q is not available as the secondary", second)
		}
	}
	a.main, a.second = main, second
	return nil
}

// hookPursuit applies a `pursuit` hook to the Realm Pursuit like SetPursuit does; an unavailable one is skipped.
func (a *Afterlife) hookPursuit(h *content.PursuitHook, e *Entry) {
	if h == nil {
		return
	}
	if pm := a.pursuit(h.Main); pm == nil || !a.available(pm) {
		return
	}
	second := h.Secondary
	if ps := a.pursuit(second); second != "" && (ps == nil || !a.available(ps) || second == h.Main) {
		second = ""
	}
	if a.main == h.Main && a.second == second {
		return
	}
	a.main, a.second = h.Main, second
	e.Pursuit = h.Main + "|" + second
}

// over reports whether the Afterlife has ended: the second death, an overthrow, the Rebirth Gate or Abiding.
func (a *Afterlife) over() bool {
	return a.status == Dead || a.status == AtGate || a.status == Abiding || a.status == AtEnd
}

// closeGate leaves the Rebirth Gate unused: the Soul stays in the Realm, and the rebirth Offer counts as declined.
func (a *Afterlife) closeGate() {
	a.status = Running
	a.declineRebirth()
}

func (a *Afterlife) enter(realmID string) {
	a.realm = a.c.Afterlife.Realm(realmID)
	a.visited = append(a.visited, realmID)
	a.realmSince = a.year - 1 // the year of arrival is the first in the Realm
	a.main, a.second = a.realm.DefaultPursuit().ID, ""
	a.syncDepth()
	a.queueMilestone(content.MilestoneArrivePrefix + realmID)
}

// milestoneCard raises a queued milestone card at once, ahead of a Role's quest card: "what do you do here?" comes
// first on arrival. It reports whether the year ends on that decision.
func (a *Afterlife) milestoneCard(y *Year) bool {
	if len(a.queue) == 0 || !strings.HasPrefix(a.queue[0], "milestone_") {
		return false
	}
	ev := a.c.Event(a.queue[0])
	a.queue = a.queue[1:]
	if ev == nil || len(ev.Choices) == 0 {
		return false
	}
	a.used[ev.ID] = true
	a.pending, a.status = ev, Deciding
	y.Decision = a.decisionOf(ev)
	a.seal(y)
	a.cur = y
	return true
}

// queueMilestone queues the milestone card of that id (when the content has it) as the next Afterlife card.
func (a *Afterlife) queueMilestone(id string) {
	if a.c.Event(id) != nil {
		a.queue = append(a.queue, id)
	}
}

// syncDepth makes the Cosmology's depth stat mirror the Depth of the current Realm.
func (a *Afterlife) syncDepth() {
	if a.cosmo.DepthStat != "" {
		a.stats[a.cosmo.DepthStat] = a.realm.Depth
	}
}

// endWarning tells the Soul how near the End of the Three Worlds is: in its first year when the mortal clock has 15
// years or fewer left, then at 10 and at 3 years left, so an Afterlife that runs out of time does not end unannounced.
func (a *Afterlife) endWarning() (Entry, bool) {
	left := a.c.World.To - a.MortalYear()
	if left <= 0 || !(a.year == 1 && left <= 15 || left == 10 || left == 3) {
		return Entry{}, false
	}
	return Entry{EventID: "end_near", Kind: KindSystem, Tone: content.ToneHard, Text: fmt.Sprintf(
		"Dưới dương thế đã là năm %d. Chỉ còn %d năm nữa là Diệt vong tam giới; muốn đầu thai, hãy nhận lời mời luân hồi trước lúc ấy.",
		a.MortalYear(), left)}, true
}

// step simulates exactly one year of the Afterlife and hands it to the trace, if one is kept.
func (a *Afterlife) step() Year {
	y := a.stepYear()
	if a.rec != nil {
		*a.rec = append(*a.rec, y)
	}
	return y
}

func (a *Afterlife) stepYear() Year {
	a.year++
	y := Year{Year: a.year, Age: a.year, RealmID: a.realm.ID}
	if !a.started {
		a.started = true
		y.Entries = append(y.Entries, Entry{EventID: "arrival", Title: a.realm.Name, Text: a.realm.Text})
		if a.role != nil {
			y.Entries = append(y.Entries, Entry{EventID: "role", Title: a.role.Name, Text: a.role.Text})
		}
	}
	if !a.endSeen && a.MortalYear() >= a.c.World.To { // the mortal clock reached the last timeline year
		a.endSeen = true
		e := a.c.Afterlife.EndOfWorlds
		y.Entries = append(y.Entries, Entry{EventID: EndOfWorldsEvent, Title: e.Title, Text: e.AfterlifeText})
		a.status = AtEnd // the three worlds collapse: the Soul goes on to the End scene
		a.seal(&y)
		return y
	}
	if a.stats[a.cosmo.Vital] <= 0 { // an event card of the year before drained the Soul
		return a.secondDeath(y)
	}
	if e, ok := a.endWarning(); ok {
		y.Entries = append(y.Entries, e)
	}
	y.Entries = append(y.Entries, a.lineageYear(&y.AfterlifeIncome)...)
	if a.stats[a.cosmo.Vital] <= 0 { // starving drained the Soul
		return a.secondDeath(y)
	}

	// A Sentence moves the Soul at once; the year goes on in the new Realm (ADR 0022).
	if moved := a.sentence(); moved != nil {
		y.Entries = append(y.Entries, moved...)
		y.RealmID = a.realm.ID
	}

	// A Pursuit the Soul no longer qualifies for falls back to the Realm's default.
	main := a.pursuit(a.main)
	if main == nil || !a.available(main) {
		main = a.realm.DefaultPursuit()
		a.main = main.ID
	}
	if p := a.pursuit(a.second); a.second != "" && (p == nil || !a.available(p) || a.second == a.main) {
		a.second = ""
	}

	y.Entries = append(y.Entries, a.grow(main)...)
	paid := 0
	if main.Paid {
		paid++
	}
	if a.second != "" && a.year%2 == 0 { // the secondary Pursuit grows at half rate
		second := a.pursuit(a.second)
		y.Entries = append(y.Entries, a.grow(second)...)
		if second.Paid {
			paid++
		}
	}
	if m := a.cosmo.Money; m != nil {
		y.AfterlifeIncome.Pursuit = a.earn(m.PursuitPay, paid)
	}
	y.AfterlifeIncome.Role = a.rankYear()
	if a.stats[a.cosmo.Vital] <= 0 {
		y.Open = a.openPursuits()
		return a.secondDeath(y)
	}
	y.Entries = append(y.Entries, a.ledgerLines()...)
	if overthrow := a.climb(&y); overthrow {
		a.seal(&y)
		return y
	}
	y.Open = a.openPursuits()
	if a.milestoneCard(&y) {
		return y
	}
	if a.offerCard(&y) {
		return y
	}
	if a.questCard(&y) {
		return y
	}
	if a.watchCard(&y, main) {
		return y
	}

	if ev := a.pickEvent(); ev != nil {
		a.used[ev.ID] = true
		if len(ev.Choices) > 0 {
			a.pending, a.status = ev, Deciding
			y.Decision = a.decisionOf(ev)
			a.seal(&y)
			a.cur = &y
			return y
		}
		y.Entries = append(y.Entries, a.resolve(ev.ID, ev.Title, ev.Outcomes, false))
	}
	a.seal(&y)
	return y
}

func (a *Afterlife) secondDeath(y Year) Year {
	y.Entries = append(y.Entries, Entry{EventID: "second_death", Text: a.cosmo.SecondDeathText})
	y.Died = true
	a.status = Dead
	a.seal(&y)
	return y
}

func (a *Afterlife) seal(y *Year) {
	// A crossing card draws the mortal world, but the year around it stays in the Realm.
	if y.Decision != nil && y.Decision.Picture != nil && y.Decision.Scene != SceneCrossing {
		y.Picture = y.Decision.Picture
	} else {
		y.Picture = a.picture(nil)
	}
	y.Realm = maps.Clone(a.stats)
	y.AfterlifeMoney = a.money
	if a.figDirty {
		y.Figures = a.Figures()
		a.figDirty = false
	}
	if a.livingDirty {
		y.Living = a.Living()
		a.livingDirty = false
	}
}

// grow applies one year of a Realm Pursuit: Cosmology stats and chance meetings with inhabitants.
func (a *Afterlife) grow(p *content.RealmPursuit) []Entry {
	for _, s := range sortedKeys(p.Growth) {
		a.apply(s, p.Growth[s])
	}
	var out []Entry
	for _, m := range p.Meets {
		if a.rng.Float64() >= m.Chance {
			continue
		}
		if f := a.meet(m.Role, 0, 0); f != nil {
			out = append(out, Entry{EventID: "figure_meet", Text: a.c.Life.Figures.Texts.MeetLine(f.Role, f.Name)})
		}
	}
	return out
}

// meet adds an inhabitant or faction member to the roster unless it is full.
func (a *Afterlife) meet(role string, attachment, loyalty int) *Figure {
	d := meetDefaults[role]
	if attachment == 0 {
		attachment = d[0]
	}
	if loyalty == 0 {
		loyalty = d[1]
	}
	seed, age := a.rng.Uint64(), 20+a.rng.IntN(60)
	if len(a.figures) >= a.c.Life.Figures.Max {
		return nil
	}
	terr, year := a.death.terr, a.death.year+a.year-age
	if terr == nil {
		terr, year = a.c.World.Territories[0], a.c.World.From
	}
	rng := newRand(seed)
	ty := terr.At(year)
	sex := drawSex(rng, ty.MaleBirthShare)
	faith, standing := namingBackground(newRand(mix(seed, 0, 16)), ty, "", "")
	name := a.c.DrawName(rng, terr.ID, year, sex, faith, standing, content.PersonName{})
	a.figures = append(a.figures, Figure{
		ID: len(a.figures) + 1, Name: name.Display, BirthName: name, Sex: sex, Faith: faith, Standing: standing,
		Role: role, Age: age, Alive: true, Attachment: attachment, Loyalty: loyalty,
	})
	a.figDirty = true
	return &a.figures[len(a.figures)-1]
}

func (a *Afterlife) apply(stat string, d int) {
	if _, ok := a.stats[stat]; ok {
		a.stats[stat] = clamp100(a.stats[stat] + d)
	}
}

func clamp100(v int) int { return max(0, min(100, v)) }

// pickEvent takes a queued follow-up first, then draws at random by weight among the events of the Realm.
func (a *Afterlife) pickEvent() *content.Event {
	if len(a.queue) > 0 {
		id := a.queue[0]
		a.queue = a.queue[1:]
		return a.c.Event(id)
	}
	if a.rng.Float64() >= a.c.Life.EventChance {
		return nil
	}
	var env any = a.env() // boxed once for the whole scan
	var cands []*content.Event
	var total float64
	for _, e := range a.c.Events {
		if !slices.Contains(e.Realms, a.realm.ID) || (e.Once && a.used[e.ID]) {
			continue
		}
		if ok, err := e.Eligible(env); err != nil || !ok {
			continue
		}
		cands = append(cands, e)
		total += a.seenWeight(e.ID, e.Weight)
	}
	if len(cands) == 0 {
		return nil
	}
	r := a.rng.Float64() * total
	for _, e := range cands {
		w := a.seenWeight(e.ID, e.Weight)
		if r < w {
			return e
		}
		r -= w
	}
	return cands[len(cands)-1]
}

func (a *Afterlife) resolve(eventID, title string, outs []content.Outcome, fromChoice bool) Entry {
	env := a.env()
	weights := make([]float64, len(outs))
	hits := make([][]*content.Odds, len(outs))
	var total float64
	for i := range outs {
		weights[i], hits[i] = outs[i].Adjusted(env)
		total += weights[i]
	}
	r := a.rng.Float64() * total
	pickIdx := len(outs) - 1
	for i, w := range weights {
		if r < w {
			pickIdx = i
			break
		}
		r -= w
	}
	pick := outs[pickIdx]
	e := Entry{EventID: eventID, Title: title, Text: pick.Text}
	if len(hits[pickIdx]) > 0 || fromChoice && rolled(weights) {
		e.Explanation = explainHits(a.c, hits[pickIdx])
	}
	for _, s := range sortedKeys(pick.Effects.Stats) {
		a.apply(s, pick.Effects.Stats[s])
		e.Effects = append(e.Effects, Effect{Stat: s, Delta: pick.Effects.Stats[s]})
	}
	for _, f := range pick.Figures {
		a.meet(f.Role, f.Attachment, f.Loyalty)
	}
	if pick.Then != "" {
		a.queue = append(a.queue, pick.Then)
	}
	a.hookPursuit(pick.Pursuit, &e)
	return e
}

func (a *Afterlife) decisionOf(e *content.Event) *Decision {
	d := &Decision{EventID: e.ID, Title: e.Title, Text: e.Text, Picture: a.picture(e.Scene)}
	env := a.env()
	for _, c := range e.Choices {
		d.Choices = append(d.Choices, ChoiceOption{ID: c.ID, Label: c.Label, Risk: riskIn(env, c.Outcomes),
			Effects: outcomeHints(env, c.Outcomes)})
	}
	d.Order = displayOrder(a.seed, a.year, e.ID, len(d.Choices))
	return d
}
