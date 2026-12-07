package engine

import (
	"slices"
	"strings"

	"cestlavie/server/content"
)

// Life facts (ADR 0012): named, persistent truths of a Life. They are part of the Life's state, so a replay
// from the choice log rebuilds them like everything else; nothing here draws from the Life's RNG.

// FactView is one fact as the client shows it: a flag reads as its label, a fact with a value as that value's label.
type FactView struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Value string `json:"value,omitempty"`
}

// plan is a card scheduled for a year (from a `plan` hook). A retry is a plan a card wrote for itself (an exam
// sat again after a failure): it brings a `once` card back, but only while the card's `when` holds then.
type plan struct {
	event string
	year  int
	retry bool
	until int // the last year the card still makes sense (0 = no limit): a plan held over past it is dropped
}

// Facts returns the facts the Life holds now, in the order facts.yml declares them.
func (l *Life) Facts() []FactView {
	out := factViews(l.c, l.facts)
	if v, ok := l.homesickView(); ok { // homesickness is derived, not a fact, but the player reads it beside them
		out = append(out, v)
	}
	return out
}

func factViews(c *content.Bundle, state map[string]string) []FactView {
	var out []FactView
	for _, def := range c.Facts.Facts {
		v, set := state[def.ID]
		if !set {
			continue
		}
		// An illness not yet diagnosed is not named beside "Đã có triệu chứng, chưa rõ bệnh" (2026-12-02 playtest:
		// "Mắc bệnh tim" showed with it).
		if def.ID == content.FactIllness && state[content.FactIllnessStage] == "symptoms" {
			continue
		}
		view := FactView{ID: def.ID, Label: def.Label}
		if len(def.Values) > 0 {
			fv := def.Value(v)
			if fv == nil {
				continue
			}
			view.Label, view.Value = fv.Label, v
		}
		out = append(out, view)
	}
	return out
}

// factEnv is the `facts` map of the environment, rebuilt only when a fact changes.
func (l *Life) factEnv() map[string]any {
	if l.factEnvCache == nil {
		l.factEnvCache = l.c.FactEnv(l.facts)
	}
	return l.factEnvCache
}

// apartRoles are the Figure roles that do not live with the Life now (nil when none).
func (l *Life) apartRoles() map[string]bool {
	if len(l.facts) == 0 {
		return nil
	}
	return l.c.ApartRoles(l.facts)
}

// renewFact sets the flag fact id and dates it this year even when it was already set, so `fact_age` counts from
// the latest time (a second bereavement starts the mourning again).
func (l *Life) renewFact(id string) {
	l.setFacts(&content.FactHook{Set: []string{id}})
	l.factYear[id] = l.year
}

// setFacts applies a `facts` hook: set flags, then values, then clears. The roster and the facts are re-sent
// to the client when something changed.
func (l *Life) setFacts(h *content.FactHook) {
	if h == nil {
		return
	}
	changed := false
	put := func(id, v string) {
		if old, ok := l.facts[id]; !ok || old != v {
			if l.facts == nil {
				l.facts = map[string]string{}
			}
			l.facts[id] = v
			if l.factYear == nil {
				l.factYear = map[string]int{}
			}
			l.factYear[id] = l.year
			changed = true
		}
	}
	for _, id := range h.Set {
		put(id, "true")
	}
	for _, id := range sortedStringKeys(h.SetValues) {
		put(id, h.SetValues[id])
	}
	for _, id := range h.Clear {
		if _, ok := l.facts[id]; ok {
			delete(l.facts, id)
			delete(l.factYear, id)
			changed = true
		}
	}
	if changed {
		l.factEnvCache = nil
		l.factsDirty, l.figDirty = true, true
		l.refreshAway() // closures and terms read facts
	}
}

func sortedStringKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// fadeApart lowers the attachment of every living Figure who does not live with the Life, down to the content floor.
func (l *Life) fadeApart() {
	apart := l.apartRoles()
	if apart == nil {
		return
	}
	cfg := l.c.Facts
	for i := range l.figures {
		f := &l.figures[i]
		if f.Alive && apart[f.Role] && f.Attachment > cfg.ApartFloor && cfg.ApartFade > 0 {
			f.Attachment = max(cfg.ApartFloor, f.Attachment-cfg.ApartFade)
			l.figDirty = true
		}
	}
}

// schedule applies a `plan` hook of the card `by` (empty for a spend): the card is due InYears after `from`.
func (l *Life) schedule(h *content.PlanHook, from int, by string) {
	if h != nil {
		l.plans = append(l.plans, plan{event: h.Event, year: from + h.InYears, retry: by != "" && h.Event == by})
	}
}

// duePlan takes the first scheduled card that is due (only one already a year late when overdue is set); one that
// can no longer be drawn here is dropped.
func (l *Life) duePlan(jobID string, overdue bool) *content.Event {
	place := l.confinement()
	for i := 0; i < len(l.plans); {
		p := l.plans[i]
		if p.year > l.year || overdue && p.year >= l.year {
			i++
			continue
		}
		if p.until > 0 && l.year > p.until { // too late to say it: news of a job lost years ago
			l.plans = slices.Delete(l.plans, i, i+1)
			continue
		}
		// A confined Life (ADR 0015) keeps a plan written for the outside until it is free again.
		if e := l.c.Event(p.event); place != "" && e != nil && !e.DrawableIn(place) {
			l.plans[i].year = l.year + 1
			i++
			continue
		}
		l.plans = slices.Delete(l.plans, i, i+1)
		// A `once` card already played (drawn at random before its plan came due) is not asked twice, unless the card
		// planned itself (a retry), which then needs its `when` to hold as a planned card does. A card that is not
		// `once` needs no such leave: a plan-only card (`when: "false"`, its conditions in `still`) that plans itself
		// again comes back (2026-12-01 playtest: an exit permit or visa "wait until next year" never returned, and
		// the route it left set locked the way abroad for the rest of the Life).
		if e := l.c.Event(p.event); e != nil && (!(e.Once && l.used[e.ID]) || p.retry && l.holdsNow(e)) && !l.skipHeavy(e.Heavy) && e.InBucket(l.terr.ID, l.year) && e.ForOrigin(l.origin.Territory) && e.InOccupation(jobID, l.work.rank) && e.StillHolds(l.env()) && l.plannedHolds(e) {
			return e
		}
	}
	return nil
}

// planOverdue reports whether a plan is already a year late and not expired.
func (l *Life) planOverdue() bool {
	for _, p := range l.plans {
		if p.year < l.year && (p.until == 0 || l.year <= p.until) {
			return true
		}
	}
	return false
}

// planDue reports, without drawing from the RNG or touching the plans, whether a plan has come due this year.
func (l *Life) planDue() bool {
	for _, p := range l.plans {
		if p.year <= l.year && (p.until == 0 || l.year <= p.until) {
			return true
		}
	}
	return false
}

// plannedHolds reports whether a follow-up or planned card may still be drawn: a `planned` card needs its `when`
// to hold now, any other follows regardless.
func (l *Life) plannedHolds(e *content.Event) bool {
	return !e.Planned || l.holdsNow(e)
}

// holdsNow reports whether the card's `when` holds for the Life now.
func (l *Life) holdsNow(e *content.Event) bool {
	ok, err := e.Eligible(l.env())
	return err == nil && ok
}

// hookPursuit applies a `pursuit` hook like SetPursuit does, without simulating forward: an unavailable
// Pursuit is skipped. A change is returned as "main|secondary" in the entry, so the ledger shows it.
func (l *Life) hookPursuit(h *content.PursuitHook, e *Entry) {
	if h == nil {
		return
	}
	env := l.env()
	if pm := l.c.Pursuit(h.Main); pm == nil || !pm.Available(env) {
		return
	}
	second := h.Secondary
	if ps := l.c.Pursuit(second); second != "" && (ps == nil || !ps.Available(env) || second == h.Main) {
		second = ""
	}
	if l.main == h.Main && l.second == second {
		return
	}
	l.main, l.second = h.Main, second
	e.Pursuit = h.Main + "|" + second
}

// hookPartner applies a `partner` hook.
func (l *Life) hookPartner(h *content.PartnerHook, eventID string, e *Entry) {
	switch {
	case h == nil:
	case h.Add != "":
		l.addPartner(h.Add, eventID)
	case h.Promote:
		if i := l.firstAlive(content.RolePartner); i >= 0 && !l.hasAlive(content.RoleSpouse) {
			f := &l.figures[i]
			f.Role = content.RoleSpouse
			f.Attachment = min(100, f.Attachment+l.c.Facts.Partner.PromoteAttachment)
			l.marryNames(f)
			l.weddingWorth = l.money.NetWorth
			l.figDirty = true
		}
	case h.Friend:
		l.friendBecomesPartner()
	case h.End:
		i := l.firstAlive(content.RolePartner)
		if i < 0 {
			i = l.firstAlive(content.RoleSpouse)
		}
		if i >= 0 {
			f := &l.figures[i]
			if f.Role == content.RoleSpouse {
				l.divorce(f, e)
			}
			f.Role = content.RoleEx
			f.Attachment = max(0, f.Attachment-l.c.Facts.Partner.EndAttachmentLoss)
			l.figDirty = true
		}
	}
	if h != nil && h.Bond != 0 {
		if i := l.bondIndex(); i >= 0 {
			f := &l.figures[i]
			f.Attachment = max(0, min(100, f.Attachment+h.Bond))
			l.figDirty = true
		}
	}
}

// bondIndex is the living spouse, else the living partner (-1 without either).
func (l *Life) bondIndex() int {
	if i := l.firstAlive(content.RoleSpouse); i >= 0 {
		return i
	}
	return l.firstAlive(content.RolePartner)
}

// bond is the attachment of the living spouse or partner, 0 without one.
func (l *Life) bond() int {
	if i := l.bondIndex(); i >= 0 {
		return l.figures[i].Attachment
	}
	return 0
}

// fillFamilyNames fills {partner} (the living partner or spouse, else the latest ex) and {child} (the newest child)
// into an outcome's text, so that a card can tell the name of the person it just brought in.
func (l *Life) fillFamilyNames(text string) string {
	text = l.fillKinNames(text)
	if !strings.Contains(text, "{") {
		return text
	}
	if strings.Contains(text, "{partner}") {
		name := ""
		if i := l.bondIndex(); i >= 0 {
			name = l.figures[i].Name
		} else if i := slices.IndexFunc(l.figures, func(f Figure) bool { return f.Role == content.RoleEx }); i >= 0 {
			name = l.figures[i].Name
		}
		text = strings.ReplaceAll(text, "{partner}", name)
	}
	if strings.Contains(text, "{office}") { // the Office held, or the one an outcome just ended (ADR 0017)
		text = strings.ReplaceAll(text, "{office}", l.officeTitle())
	}
	if strings.Contains(text, "{child}") {
		name := ""
		for i := len(l.figures) - 1; i >= 0; i-- {
			if l.figures[i].Role == content.RoleChild {
				name = l.figures[i].Name
				break
			}
		}
		text = strings.ReplaceAll(text, "{child}", name)
	}
	return text
}

func (l *Life) firstAlive(role string) int {
	return slices.IndexFunc(l.figures, func(f Figure) bool { return f.Alive && f.Role == role })
}

// addPartner adds a new partner or spouse unless the roster is full or the Life already has one. The sex follows
// the content's historical shares, drawn from a stream of its own.
// addPartner adds the prospect of the choice being resolved (ADR 0023): the person the card showed.
func (l *Life) addPartner(role, eventID string) {
	if l.canAddPartner(role) {
		l.addBuilt(l.prospect(role, eventID, l.choosing))
	}
}

// canAddPartner: room on the roster, no living spouse, and no living partner when the role is partner.
func (l *Life) canAddPartner(role string) bool {
	return !l.rosterFull() && !l.hasAlive(content.RoleSpouse) && (role != content.RolePartner || !l.hasAlive(content.RolePartner))
}

// partnerSex draws the sex of a new partner: the player's own sex at the share of that year, else the other.
func (l *Life) partnerSex() string {
	same := newRand(mix(l.seed, len(l.figures)+1, 17)).Float64() < l.c.Facts.Partner.SameSexAt(l.year)
	if (l.origin.Sex == "male") == same {
		return "male"
	}
	return "female"
}

// marryNames applies the Western custom of taking a surname on marriage, when the partner is of the other sex.
func (l *Life) marryNames(f *Figure) {
	if f.Sex == l.origin.Sex || !westernMarriage(l.terr.ID, l.year, mix(l.seed, f.ID, 15)) {
		return
	}
	if f.Sex == "female" {
		f.takeSurname(l.identity.BirthName.Surname, l.terr.ID)
		return
	}
	id := &l.identity
	id.MarriedSurname = f.BirthName.Surname
	if id.override == "" {
		id.Name = id.BirthName.Given + " " + id.MarriedSurname
	}
}

// birthFactStream is the salt of the birth draws of facts (facts.yml `at_birth`), apart from every other stream.
const birthFactStream = 0x2f8b6e14d97ac035

// drawBirthFacts sets the facts drawn at birth, one draw per fact in declared order.
func (l *Life) drawBirthFacts() {
	var env content.Env
	ready := false
	rng := l.workRand(l.birthYear, birthFactStream)
	for _, f := range l.c.Facts.Facts {
		if len(f.AtBirth) == 0 {
			continue
		}
		if !ready {
			env, ready = l.env(), true
		}
		u := rng.Float64()
		for i := range f.AtBirth {
			r := &f.AtBirth[i]
			if !r.Holds(env) {
				continue
			}
			if u < r.Share {
				v := r.Value
				if len(f.Values) == 0 {
					v = "true"
				}
				l.setFacts(&content.FactHook{SetValues: map[string]string{f.ID: v}})
				break
			}
			u -= r.Share
		}
	}
}
