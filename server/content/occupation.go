package content

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/expr-lang/expr/vm"
)

const (
	JobOfferID   = "job_offer"
	JobDeclineID = "job_decline"
	// BusinessOfferID is the card the engine fills with the business types that fit the Life (a `plan` target).
	BusinessOfferID   = "business_offer"
	BusinessDeclineID = "business_decline"
)

type Occupation struct {
	ID      string `yaml:"id"`
	Name    string `yaml:"name"`
	Pursuit string `yaml:"pursuit"`
	Sector  string `yaml:"sector"`
	Kind    string `yaml:"kind"`
	// Informal marks a bright Occupation usually worked off the books (day labour, a smallholding, a trade of one's
	// own): it pays no social insurance. Grey and dark Occupations never do (Insured, ADR 0034).
	Informal    bool             `yaml:"informal"`
	Skill       string           `yaml:"skill"`
	Outfit      string           `yaml:"outfit"`
	ProofPath   bool             `yaml:"proof_path"` // simulation target for this Pursuit
	When        string           `yaml:"when"`
	OfferWhen   string           `yaml:"offer_when"`
	Credentials []string         `yaml:"credentials"`
	Ranks       []OccupationRank `yaml:"ranks"`
	program     *vm.Program
	offer       *vm.Program
}

type OccupationRank struct {
	ID          string   `yaml:"id"`
	Name        string   `yaml:"name"`
	Income      float64  `yaml:"income"`
	MinYears    int      `yaml:"min_years"`
	When        string   `yaml:"when"`
	Credentials []string `yaml:"credentials"`
	Growth      Growth   `yaml:"growth"`
	Cards       []string `yaml:"cards"`
	program     *vm.Program
}

type RetirementRule struct {
	Polity string `yaml:"polity"`
	From   int    `yaml:"from"`
	To     int    `yaml:"to"`
	Age    int    `yaml:"age"`
	// FemaleAge is the age for women where the law set a different one (0 = Age for everyone).
	FemaleAge int `yaml:"female_age"`
	// Social insurance (ADR 0034). Pension is the share of the insured pay a full career earns: the average of the
	// Life's insured pay (in Territory–year median incomes) times Pension times the share of FullYears it paid in
	// (35 when 0); below MinYears of contribution (10 when 0) there is no pension. Flat pays Pension of the median
	// whatever the pay (a flat state pension). Covers is "formal" (only insured Occupations and Offices pay in,
	// the default) or "all" (every worker does). Social is a pension of last resort, a share of the median paid
	// from SocialAge to a retired Life without a larger one.
	Pension   float64 `yaml:"pension"`
	MinYears  int     `yaml:"min_years"`
	FullYears int     `yaml:"full_years"`
	Flat      bool    `yaml:"flat"`
	Covers    string  `yaml:"covers"`
	Social    float64 `yaml:"social"`
	SocialAge int     `yaml:"social_age"`
}

// Social insurance coverage of a retirement rule (ADR 0034).
const (
	CoversFormal = "formal"
	CoversAll    = "all"
)

// Insured reports whether the Occupation pays social insurance where only formal work is covered (ADR 0034).
func (o *Occupation) Insured() bool { return o.Kind == "bright" && !o.Informal }

// Years returns the contribution years for a full pension and the fewest that give one (defaults 35 and 10).
func (r RetirementRule) Years() (full, least int) {
	full, least = r.FullYears, r.MinYears
	if full == 0 {
		full = 35
	}
	if least == 0 {
		least = 10
	}
	return full, least
}

func (b *Bundle) Occupation(id string) *Occupation { return b.occupations[id] }

func (o *Occupation) Available(env Env) bool {
	return o.CanApply(env) && matches(o.offer, env)
}

// CanApply checks entry requirements. The offer board can be more selective.
func (o *Occupation) CanApply(env Env) bool {
	return hasCredentials(o.Credentials, env) && matches(o.program, env) && len(o.Ranks) > 0 && o.Ranks[0].Available(env)
}

func (r OccupationRank) Available(env Env) bool {
	return hasCredentials(r.Credentials, env) && matches(r.program, env)
}

func hasCredentials(ids []string, env Env) bool {
	for _, id := range ids {
		if !env.Credentials[id] {
			return false
		}
	}
	return true
}

func matches(program *vm.Program, env Env) bool {
	if program == nil {
		return true
	}
	out, err := run(program, env)
	ok, _ := out.(bool)
	return err == nil && ok
}

// vms keeps expr VMs for reuse: a year evaluates thousands of card conditions, and a fresh VM for each was a
// large share of the allocations.
var vms = sync.Pool{New: func() any { return new(vm.VM) }}

// run is expr.Run on a pooled VM.
func run(program *vm.Program, env any) (any, error) {
	v := vms.Get().(*vm.VM)
	out, err := v.Run(program, env)
	clear(v.Stack[:cap(v.Stack)]) // drop the references to env and its values before the VM goes back
	vms.Put(v)
	return out, err
}

func (b *Bundle) loadOccupations(raw []byte, bad func(error)) {
	if raw == nil {
		return
	}
	var file struct {
		Occupations []*Occupation    `yaml:"occupations"`
		Retirement  []RetirementRule `yaml:"retirement"`
		JobSearch   *JobSearch       `yaml:"job_search"`
	}
	if err := decode(raw, &file); err != nil {
		bad(err)
		return
	}
	b.Occupations, b.Retirement = file.Occupations, file.Retirement
	b.checkJobSearch(file.JobSearch, bad)
	if file.JobSearch != nil {
		b.JobSearch = *file.JobSearch
	}
	if n := len(b.Occupations); n < 60 || n > 95 {
		bad(fmt.Errorf("Occupation catalogue has %d entries, want 60–95", n))
	}
	b.occupations = make(map[string]*Occupation, len(file.Occupations))
	proofPaths := make(map[string]bool)
	checkCredentials := func(where string, ids []string) {
		for _, id := range ids {
			if b.Credential(id) == nil {
				bad(fmt.Errorf("%s: broken reference credentials=%q", where, id))
			}
		}
	}
	for _, o := range file.Occupations {
		if o == nil {
			bad(fmt.Errorf("empty Occupation"))
			continue
		}
		if o.ID == "" || strings.Contains(o.ID, ":") || b.occupations[o.ID] != nil || o.Name == "" {
			bad(fmt.Errorf("invalid or duplicate Occupation %q", o.ID))
		}
		b.occupations[o.ID] = o
		if o.Outfit == "" {
			bad(fmt.Errorf("Occupation %q: missing outfit", o.ID))
		} else if !slices.Contains(b.Scene.Outfits, o.Outfit) {
			bad(fmt.Errorf("Occupation %q: unknown outfit %q", o.ID, o.Outfit))
		}
		if b.Pursuit(o.Pursuit) == nil || !slices.Contains(Skills, o.Skill) ||
			!slices.Contains([]string{"agriculture", "industry", "services"}, o.Sector) ||
			!slices.Contains([]string{"bright", "grey", "dark"}, o.Kind) {
			bad(fmt.Errorf("Occupation %q: invalid Pursuit, Skill, sector or kind", o.ID))
		}
		if o.ProofPath {
			if proofPaths[o.Pursuit] {
				bad(fmt.Errorf("Pursuit %q has multiple proof path Occupations", o.Pursuit))
			}
			proofPaths[o.Pursuit] = true
		}
		o.program = compileWorkWhen(o.ID, o.When, bad)
		o.offer = compileWorkWhen(o.ID+" offer", o.OfferWhen, bad)
		checkCredentials(o.ID, o.Credentials)
		if len(o.Ranks) < 3 || len(o.Ranks) > 6 {
			bad(fmt.Errorf("Occupation %q must have 3–6 ranks", o.ID))
		}
		seen := map[string]bool{}
		for i := range o.Ranks {
			r := &o.Ranks[i]
			where := o.ID + "/" + r.ID
			if r.ID == "" || seen[r.ID] || r.Name == "" || r.Income <= 0 || math.IsNaN(r.Income) || math.IsInf(r.Income, 0) || r.MinYears < 0 {
				bad(fmt.Errorf("rank %q: invalid or duplicate id, missing name, invalid income or minimum years", where))
			}
			seen[r.ID] = true
			if len(r.Cards) == 0 {
				bad(fmt.Errorf("rank %q needs at least one card", where))
			}
			r.program = compileWorkWhen(where, r.When, bad)
			checkCredentials(where, r.Credentials)
			for stat := range r.Growth.Stats {
				if !validStat(stat) {
					bad(fmt.Errorf("rank %q growth: unknown stat %q", where, stat))
				}
			}
			for skill := range r.Growth.Skills {
				if !slices.Contains(Skills, skill) {
					bad(fmt.Errorf("rank %q growth: unknown Skill %q", where, skill))
				}
			}
		}
	}
	for _, r := range b.JobSearch.Reserved {
		if b.occupations[r.Occupation] == nil {
			bad(fmt.Errorf("job_search reserved: unknown Occupation %q", r.Occupation))
		}
	}
	for i, rule := range b.Retirement {
		if rule.Polity == "" || rule.From > rule.To || rule.Age < 18 || rule.Pension < 0 || math.IsNaN(rule.Pension) || math.IsInf(rule.Pension, 0) {
			bad(fmt.Errorf("invalid retirement rule for %q", rule.Polity))
		}
		full, least := rule.Years()
		if least > full || full > 50 || rule.MinYears < 0 || rule.FullYears < 0 || rule.Covers != "" && rule.Covers != CoversFormal && rule.Covers != CoversAll ||
			rule.Social < 0 || rule.Social > 1 || (rule.Social > 0) != (rule.SocialAge > 0) {
			bad(fmt.Errorf("retirement rule for %q %d–%d: min_years ≤ full_years ≤ 50, covers formal or all, social within [0,1] with a social_age", rule.Polity, rule.From, rule.To))
		}
		known := false
		for _, t := range b.World.Territories {
			for _, p := range t.Polities {
				known = known || p.ID == rule.Polity
			}
		}
		if !known {
			bad(fmt.Errorf("retirement rule has unknown Polity %q", rule.Polity))
		}
		for _, previous := range b.Retirement[:i] {
			if previous.Polity == rule.Polity && previous.From <= rule.To && previous.To >= rule.From {
				bad(fmt.Errorf("overlapping retirement rules for %q", rule.Polity))
			}
		}
	}
}

func compileWorkWhen(where, when string, bad func(error)) *vm.Program {
	if when == "" {
		return nil
	}
	p, err := compileCond(when)
	if err != nil {
		bad(fmt.Errorf("%s when expression: %w", where, err))
	}
	return p
}

func (b *Bundle) linkRankCards(bad func(error)) {
	for _, job := range b.Occupations {
		if job == nil {
			continue
		}
		for i, rank := range job.Ranks {
			for j, id := range rank.Cards {
				e := b.Event(id)
				if e == nil || slices.Contains(rank.Cards[:j], id) || len(e.Realms) > 0 || e.DebtDecision || e.ID == JobOfferID {
					bad(fmt.Errorf("Occupation %q rank %q: invalid or duplicate card %q", job.ID, rank.ID, id))
					continue
				}
				if e.jobRanks == nil {
					e.jobRanks = make(map[string]int)
				}
				if _, alreadyLinked := e.jobRanks[job.ID]; !alreadyLinked {
					e.jobRanks[job.ID] = i
				}
			}
		}
	}
}
