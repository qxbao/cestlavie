package content

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/expr-lang/expr/vm"
)

// Life facts (ADR 0012): named, persistent truths of a Life that outcomes set and clear and that later cards read
// as `facts.<id>` (a flag) or `facts.<id> == "<value>"` (a fact with values). They are declared in facts.yml.

// FactValue is one value of a fact that carries a value (for example lives_with: mother).
type FactValue struct {
	ID    string `yaml:"id"`
	Label string `yaml:"label"` // shown as the fact's line while this value holds
	// ApartFrom lists the Figure roles that no longer live with the Life while this value holds.
	ApartFrom []string `yaml:"apart_from"`
	// Upkeep is a yearly cost while the value holds, in years of the Territory-year's median income (the care of
	// an aged parent, a place in a care home). UpkeepWhile, when set, stops it once none of those Figure roles lives.
	Upkeep      float64  `yaml:"upkeep"`
	UpkeepWhile []string `yaml:"upkeep_while"`
}

// FactDef declares a fact: a flag (no values) or a value fact (the values are its only states besides unset).
type FactDef struct {
	ID    string `yaml:"id"`
	Label string `yaml:"label"` // the Vietnamese line of a flag (a value fact shows its value's label)
	// Values makes the fact carry one of these values instead of being a flag.
	Values []FactValue `yaml:"values"`
	// ApartFrom lists the Figure roles that no longer live with the Life while a flag fact is set.
	ApartFrom []string `yaml:"apart_from"`
	// Upkeep and UpkeepWhile are the yearly cost of a flag fact (see FactValue).
	Upkeep      float64  `yaml:"upkeep"`
	UpkeepWhile []string `yaml:"upkeep_while"`
	// AtBirth draws the fact when the Life is born: one draw walks the rows whose `when` holds in the birth year,
	// in order, each taking its share of the chance; the row it lands in sets its value (a flag has none), and past
	// the last share the fact stays unset.
	AtBirth []BirthFact `yaml:"at_birth"`
}

// BirthFact is one row of a fact's birth draw: the value set with chance Share when When holds at birth.
type BirthFact struct {
	Value   string  `yaml:"value"`
	Share   float64 `yaml:"share"`
	When    string  `yaml:"when"`
	program *vm.Program
}

// Holds reports whether the row applies in env.
func (r *BirthFact) Holds(env Env) bool { return matches(r.program, env) }

// UpkeepOf is the yearly cost (years of median income) the fact carries in the given state value, and the
// Figure roles it depends on.
func (f *FactDef) UpkeepOf(value string) (cost float64, while []string) {
	if len(f.Values) == 0 {
		return f.Upkeep, f.UpkeepWhile
	}
	if v := f.Value(value); v != nil {
		return v.Upkeep, v.UpkeepWhile
	}
	return 0, nil
}

// SameSexShare is the share of partners of the player's own sex up to and including the year To.
type SameSexShare struct {
	To    int     `yaml:"to"`
	Share float64 `yaml:"share"`
}

// PartnerConfig drives the partner Figure: the sex of a new partner and what promotion and ending do.
type PartnerConfig struct {
	// SameSex are the shares by era in increasing order of To; a year after the last To uses the last share.
	SameSex []SameSexShare `yaml:"same_sex"`
	// PromoteAttachment is added to the attachment of a partner who becomes the spouse.
	PromoteAttachment int `yaml:"promote_attachment"`
	// EndAttachmentLoss is taken from the attachment of a partner or spouse when the partnership ends.
	EndAttachmentLoss int `yaml:"end_attachment_loss"`
}

// SameSexAt is the share of new partners of the player's own sex in a year.
func (p PartnerConfig) SameSexAt(year int) float64 {
	for _, s := range p.SameSex {
		if year <= s.To {
			return s.Share
		}
	}
	if n := len(p.SameSex); n > 0 {
		return p.SameSex[n-1].Share
	}
	return 0
}

// FactConfig is facts.yml.
type FactConfig struct {
	// ApartFade is the attachment a Figure who is apart loses every year, down to ApartFloor.
	ApartFade  int           `yaml:"apart_fade"`
	ApartFloor int           `yaml:"apart_floor"`
	Partner    PartnerConfig `yaml:"partner"`
	Facts      []*FactDef    `yaml:"facts"`
	byID       map[string]*FactDef
}

// FactHook is the `facts` hook of an outcome or a Moment: facts to set, facts to give a value, facts to clear.
type FactHook struct {
	Set       []string          `yaml:"set"`
	SetValues map[string]string `yaml:"set_values"`
	Clear     []string          `yaml:"clear"`
}

// PlanHook schedules a card for a later year (InYears ahead, at least 1). The card is drawn whatever its `when`.
type PlanHook struct {
	Event   string `yaml:"event"`
	InYears int    `yaml:"in_years"`
}

// PursuitHook sets the Life's Pursuit (or the Afterlife's Realm Pursuit) like a Pursuit change by the player.
// An unavailable Pursuit is skipped, so a card can offer one the Life may not be able to take.
type PursuitHook struct {
	Main      string `yaml:"main"`
	Secondary string `yaml:"secondary"`
}

// PartnerHook changes the partnership: adds a partner or spouse, promotes the partner to spouse, or ends the
// partnership of the living partner (or else spouse). Exactly one of the three.
type PartnerHook struct {
	Add     string `yaml:"add"` // RolePartner or RoleSpouse: a new Figure whose sex follows PartnerConfig
	Promote bool   `yaml:"promote"`
	End     bool   `yaml:"end"`
	// Friend makes the closest friend who fits (figures.kin.friend_partner) the partner.
	Friend bool `yaml:"friend"`
	// Bond changes the attachment of the living partner or spouse (after the rest of the hook); alone or with an add.
	Bond int `yaml:"bond"`
}

// Fact looks a declared fact up by id (nil if unknown).
func (b *Bundle) Fact(id string) *FactDef { return b.Facts.byID[id] }

// Value looks a value of the fact up by id (nil if the fact has no such value).
func (f *FactDef) Value(id string) *FactValue {
	for i := range f.Values {
		if f.Values[i].ID == id {
			return &f.Values[i]
		}
	}
	return nil
}

// FactEnv is the `facts` map of Env for the given state (fact id → "" for a flag that is set, or the value):
// every declared fact has a key, a flag as a bool and a value fact as its value ("" when unset).
func (b *Bundle) FactEnv(state map[string]string) map[string]any {
	env := make(map[string]any, len(b.Facts.Facts))
	for _, f := range b.Facts.Facts {
		v, set := state[f.ID]
		if len(f.Values) == 0 {
			env[f.ID] = set
		} else {
			env[f.ID] = v
		}
	}
	return env
}

// ApartRoles reports whether the state puts a Figure role apart from the Life's household.
func (b *Bundle) ApartRoles(state map[string]string) map[string]bool {
	var out map[string]bool
	add := func(roles []string) {
		for _, r := range roles {
			if out == nil {
				out = map[string]bool{}
			}
			out[r] = true
		}
	}
	for _, f := range b.Facts.Facts {
		v, set := state[f.ID]
		if !set {
			continue
		}
		if len(f.Values) == 0 {
			add(f.ApartFrom)
		} else if fv := f.Value(v); fv != nil {
			add(fv.ApartFrom)
		}
	}
	return out
}

var factID = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func (b *Bundle) loadFacts(raw []byte, add func(error)) {
	b.Facts = FactConfig{byID: map[string]*FactDef{}}
	if raw == nil {
		return
	}
	if err := decode(raw, &b.Facts); err != nil {
		add(err)
		return
	}
	c := &b.Facts
	c.byID = map[string]*FactDef{}
	if c.ApartFade < 0 || c.ApartFade > 100 || c.ApartFloor < 0 || c.ApartFloor > 100 {
		add(errors.New("apart_fade and apart_floor must be within [0,100]"))
	}
	p := c.Partner
	if p.PromoteAttachment < 0 || p.PromoteAttachment > 100 || p.EndAttachmentLoss < 0 || p.EndAttachmentLoss > 100 {
		add(errors.New("partner: promote_attachment and end_attachment_loss must be within [0,100]"))
	}
	for i, s := range p.SameSex {
		if s.Share < 0 || s.Share > 0.5 || math.IsNaN(s.Share) || (i > 0 && s.To <= p.SameSex[i-1].To) {
			add(fmt.Errorf("partner.same_sex[%d]: share must be within [0,0.5] and `to` must increase", i))
		}
	}
	checkRoles := func(what string, roles []string) {
		for _, r := range roles {
			if !slices.Contains(Roles, r) {
				add(fmt.Errorf("%s: apart_from has unknown role %q", what, r))
			}
		}
	}
	for _, f := range c.Facts {
		bad := func(format string, a ...any) { add(fmt.Errorf("fact %q: "+format, append([]any{f.ID}, a...)...)) }
		if !factID.MatchString(f.ID) {
			bad("id must be lower snake case")
			continue
		}
		if c.byID[f.ID] != nil {
			bad("duplicate id")
			continue
		}
		c.byID[f.ID] = f
		if strings.TrimSpace(f.Label) == "" && len(f.Values) == 0 {
			bad("a flag fact needs a label")
		}
		if len(f.Values) > 0 && (f.Label != "" || len(f.ApartFrom) > 0) {
			bad("a fact with values takes its label and apart_from from each value")
		}
		checkRoles("fact "+f.ID, f.ApartFrom)
		checkRoles("fact "+f.ID, f.UpkeepWhile)
		if f.Upkeep < 0 || f.Upkeep > 5 || len(f.Values) > 0 && (f.Upkeep != 0 || len(f.UpkeepWhile) > 0) {
			bad("upkeep must be within [0,5] and belongs to a flag fact or to each value")
		}
		var shares float64
		for i := range f.AtBirth {
			r := &f.AtBirth[i]
			if r.Share <= 0 || r.Share > 1 || len(f.Values) > 0 && f.Value(r.Value) == nil || len(f.Values) == 0 && r.Value != "" {
				bad("at_birth[%d]: share must be within (0,1] and value one of the fact's values (none for a flag)", i)
			}
			if r.When == "" {
				shares += r.Share
			}
			r.program = compileWorkWhen(fmt.Sprintf("fact %s at_birth[%d]", f.ID, i), r.When, add)
		}
		if shares > 1 {
			bad("at_birth: the unconditional shares add up to more than 1")
		}
		seen := map[string]bool{}
		for _, v := range f.Values {
			if !factID.MatchString(v.ID) || seen[v.ID] {
				bad("value %q has an invalid or duplicate id", v.ID)
			}
			seen[v.ID] = true
			if strings.TrimSpace(v.Label) == "" {
				bad("value %q needs a label", v.ID)
			}
			checkRoles(fmt.Sprintf("fact %s value %s", f.ID, v.ID), v.ApartFrom)
			checkRoles(fmt.Sprintf("fact %s value %s", f.ID, v.ID), v.UpkeepWhile)
			if v.Upkeep < 0 || v.Upkeep > 5 {
				bad("value %q: upkeep must be within [0,5]", v.ID)
			}
		}
	}
}

var (
	factRef      = regexp.MustCompile(`\bfacts(?:\.([A-Za-z_][A-Za-z0-9_]*)|\["([^"]+)"\]|\['([^']+)'\])`)
	factCompared = regexp.MustCompile(`\bfacts\.([A-Za-z_][A-Za-z0-9_]*)\s*[!=]=\s*"([^"]*)"`)
)

// checkFactRefs reports every fact an expression reads that is not declared, and every value it compares
// a value fact with that the fact does not have.
func (b *Bundle) checkFactRefs(where, src string) []error {
	if !strings.Contains(src, "facts") {
		return nil
	}
	var errs []error
	for _, m := range factRef.FindAllStringSubmatch(src, -1) {
		id := m[1] + m[2] + m[3]
		if b.Fact(id) == nil {
			errs = append(errs, fmt.Errorf("%s: broken reference facts.%s", where, id))
		}
	}
	for _, m := range factCompared.FindAllStringSubmatch(src, -1) {
		f := b.Fact(m[1])
		if f == nil {
			continue
		}
		if len(f.Values) == 0 || (m[2] != "" && f.Value(m[2]) == nil) {
			errs = append(errs, fmt.Errorf("%s: fact %q has no value %q", where, m[1], m[2]))
		}
	}
	return errs
}

// checkFactHook validates a `facts` hook.
func (b *Bundle) checkFactHook(where string, h *FactHook) []error {
	if h == nil {
		return nil
	}
	var errs []error
	for _, id := range h.Set {
		if f := b.Fact(id); f == nil || len(f.Values) > 0 {
			errs = append(errs, fmt.Errorf("%s: facts.set %q must be a declared flag fact", where, id))
		}
	}
	for id, v := range h.SetValues {
		if f := b.Fact(id); f == nil || f.Value(v) == nil {
			errs = append(errs, fmt.Errorf("%s: facts.set_values %q: %q must be a declared value of a declared fact", where, id, v))
		}
	}
	for _, id := range h.Clear {
		if b.Fact(id) == nil {
			errs = append(errs, fmt.Errorf("%s: facts.clear %q is not a declared fact", where, id))
		}
	}
	return errs
}

// checkPlanHook validates a `plan` hook: the card exists and is one the engine can draw.
func (b *Bundle) checkPlanHook(where string, h *PlanHook) []error {
	if h == nil {
		return nil
	}
	var errs []error
	if target := b.byID[h.Event]; target == nil || target.DebtDecision || target.ID == JobOfferID || len(target.Realms) > 0 {
		errs = append(errs, fmt.Errorf("%s: broken reference plan.event=%q (needs a Life card)", where, h.Event))
	}
	if h.InYears < 1 || h.InYears > MaxAge {
		errs = append(errs, fmt.Errorf("%s: plan.in_years %d must be within [1,%d]", where, h.InYears, MaxAge))
	}
	return errs
}

// checkPursuitHook validates a `pursuit` hook.
// A Life card names Life Pursuits; an Afterlife card names Pursuits of its own Realms or of a Role's ranks.
func (b *Bundle) checkPursuitHook(e *Event, where string, h *PursuitHook) []error {
	if h == nil {
		return nil
	}
	var errs []error
	if h.Main == "" {
		errs = append(errs, fmt.Errorf("%s: pursuit.main is required", where))
	}
	for _, id := range []string{h.Main, h.Secondary} {
		if id != "" && !b.knownPursuit(e, id) {
			errs = append(errs, fmt.Errorf("%s: broken reference pursuit=%q", where, id))
		}
	}
	if h.Main != "" && h.Main == h.Secondary {
		errs = append(errs, fmt.Errorf("%s: pursuit.secondary must differ from main", where))
	}
	return errs
}

// checkPartnerHook validates a `partner` hook.
func (b *Bundle) checkPartnerHook(where string, h *PartnerHook) []error {
	if h == nil {
		return nil
	}
	n := 0
	if h.Add != "" {
		n++
	}
	if h.Promote {
		n++
	}
	if h.End {
		n++
	}
	if h.Friend {
		n++
	}
	var errs []error
	if n > 1 || (n == 0 && h.Bond == 0) {
		errs = append(errs, fmt.Errorf("%s: partner needs one of add, promote, end, friend (or a bond change)", where))
	}
	if h.Bond < -100 || h.Bond > 100 {
		errs = append(errs, fmt.Errorf("%s: partner.bond %d must be within [-100,100]", where, h.Bond))
	}
	if h.End && h.Bond != 0 {
		errs = append(errs, fmt.Errorf("%s: partner.bond cannot go with end", where))
	}
	if h.Add != "" && h.Add != RolePartner && h.Add != RoleSpouse {
		errs = append(errs, fmt.Errorf("%s: partner.add %q must be partner or spouse", where, h.Add))
	}
	return errs
}

// knownPursuit reports whether the Pursuit id exists for the card: a Life Pursuit, or for an Afterlife card
// a Pursuit of one of its Realms or of any Role's ranks.
func (b *Bundle) knownPursuit(e *Event, id string) bool {
	if len(e.Realms) == 0 {
		return b.Pursuit(id) != nil
	}
	for _, rid := range e.Realms {
		if r := b.Afterlife.Realm(rid); r != nil && r.Pursuit(id) != nil {
			return true
		}
	}
	for _, role := range b.Afterlife.Roles {
		for _, k := range role.Ranks {
			if slices.ContainsFunc(k.Pursuits, func(p RealmPursuit) bool { return p.ID == id }) {
				return true
			}
		}
	}
	return false
}
