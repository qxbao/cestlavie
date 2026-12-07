package content

import (
	"fmt"
	"math"
	"strings"
)

// JobSearch is the job search of occupations.yml (`job_search`): a search started in one year (the "Tìm việc"
// button or the free spend row) brings the job board or one line with the reason nothing was found the next year.
type JobSearch struct {
	// Base is the chance that a search finds work before Odds; the result is clamped to [0, 1].
	Base float64 `yaml:"base"`
	// Odds scale Base from the circumstances; each needs a `why`. A failure names the why of the strongest
	// modifier below 1 that applied, or FailWhy when none did.
	Odds []Odds `yaml:"odds"`
	// MinRaise is the pay rise an offer to an employed Life needs (0.05 = 5%), unless it starts at a higher rank.
	MinRaise float64 `yaml:"min_raise"`
	// MaxCut is the pay cut an offer to an employed Life may carry (0.1 = 10% less): a move sideways into another
	// trade. One better offer (MinRaise or a higher rank) still leads the board when there is one.
	MaxCut float64 `yaml:"max_cut"`
	// ReferralRelations is the Relations from which an offer may come through people the Life knows.
	ReferralRelations int        `yaml:"referral_relations"`
	StartText         string     `yaml:"start_text"` // the ledger line when the search starts
	FailTitle         string     `yaml:"fail_title"`
	FailText          string     `yaml:"fail_text"`     // {why}
	FailWhy           string     `yaml:"fail_why"`      // the reason when no modifier below 1 applied
	NoBetterWhy       string     `yaml:"no_better_why"` // an employed Life found work, but nothing better than its own
	NoneWhy           string     `yaml:"none_why"`      // no Occupation is open to the Life at all
	Reasons           JobReasons `yaml:"reasons"`
	// Sectors names the employment sectors in the sector reason; CredentialNames names a Credential in the
	// credential reason (the Credential's own name, lowercased, otherwise).
	Sectors         map[string]string `yaml:"sectors"`
	CredentialNames map[string]string `yaml:"credential_names"`
	// Reserved keeps a seat on the board for an Occupation while the Life holds a fact (the civil-service exam
	// passed: the civil service, playtest 2026-12-07). The offer comes whenever the Occupation is open, past the
	// pay-cut filter, with its own reason.
	Reserved []JobReserve `yaml:"reserved"`
}

// JobReserve is one seat kept on the job board: Occupation while Fact holds, with Reason under it.
type JobReserve struct {
	Fact       string `yaml:"fact"`
	Occupation string `yaml:"occupation"`
	Reason     string `yaml:"reason"`
}

// JobReasons are the templates of the one reason line under each offer of the job board.
type JobReasons struct {
	Experience string `yaml:"experience"` // {years} {job}: years in the same or a related trade
	Credential string `yaml:"credential"` // {credential}
	Referral   string `yaml:"referral"`
	RankUp     string `yaml:"rank_up"`
	Sector     string `yaml:"sector"` // {sector}: the largest employment sector of the Territory-year
	Vacancy    string `yaml:"vacancy"`
	Pursuit    string `yaml:"pursuit"` // {pursuit}: an offer in the trade of the Life's main Pursuit
}

// Chance returns the odds of a search finding work in env and the reason a failure names.
func (j *JobSearch) Chance(env Env) (float64, string) {
	p, why, low := j.Base, j.FailWhy, 1.0
	for i := range j.Odds {
		od := &j.Odds[i]
		if od.program != nil && !matches(od.program, env) {
			continue
		}
		p *= od.Mult
		if od.Mult < low {
			low, why = od.Mult, od.Why
		}
	}
	return math.Max(0, math.Min(1, p)), why
}

func (b *Bundle) checkJobSearch(j *JobSearch, bad func(error)) {
	if j == nil {
		bad(fmt.Errorf("job_search is missing"))
		return
	}
	if !(j.Base > 0 && j.Base <= 1) || !(j.MinRaise >= 0 && j.MinRaise < 1) || !(j.MaxCut >= 0 && j.MaxCut < 1) || j.ReferralRelations < 0 || j.ReferralRelations > 100 {
		bad(fmt.Errorf("job_search: base must be in (0,1], min_raise and max_cut in [0,1) and referral_relations in [0,100]"))
	}
	r := j.Reasons
	for name, text := range map[string]string{
		"start_text": j.StartText, "fail_title": j.FailTitle, "fail_text": j.FailText, "fail_why": j.FailWhy,
		"no_better_why": j.NoBetterWhy, "none_why": j.NoneWhy, "reasons.experience": r.Experience,
		"reasons.credential": r.Credential, "reasons.referral": r.Referral, "reasons.rank_up": r.RankUp,
		"reasons.sector": r.Sector, "reasons.vacancy": r.Vacancy, "reasons.pursuit": r.Pursuit,
	} {
		if strings.TrimSpace(text) == "" {
			bad(fmt.Errorf("job_search: %s is missing", name))
		}
	}
	for template, keys := range map[string][]string{
		j.FailText: {"{why}"}, r.Experience: {"{years}", "{job}"}, r.Credential: {"{credential}"}, r.Sector: {"{sector}"},
	} {
		for _, key := range keys {
			if !strings.Contains(template, key) {
				bad(fmt.Errorf("job_search: %q needs %s", template, key))
			}
		}
	}
	for _, sector := range []string{"agriculture", "industry", "services"} {
		if j.Sectors[sector] == "" {
			bad(fmt.Errorf("job_search: sectors needs a name for %q", sector))
		}
	}
	for id, name := range j.CredentialNames {
		if b.Credential(id) == nil || name == "" {
			bad(fmt.Errorf("job_search: credential_names has unknown Credential %q or an empty name", id))
		}
	}
	for i, r := range j.Reserved {
		if b.Fact(r.Fact) == nil || strings.TrimSpace(r.Reason) == "" || r.Occupation == "" {
			bad(fmt.Errorf("job_search reserved[%d]: needs a declared fact, an Occupation and a reason", i))
		}
	}
	for i := range j.Odds {
		od := &j.Odds[i]
		where := fmt.Sprintf("job_search odds[%d]", i)
		if !(od.Mult > 0) || math.IsInf(od.Mult, 0) || od.Why == "" {
			bad(fmt.Errorf("%s needs mult > 0 and a why", where))
		}
		if od.When == "" {
			continue
		}
		p, err := compileCond(od.When)
		if err != nil {
			bad(fmt.Errorf("%s expression %q is invalid: %w", where, od.When, err))
		}
		od.program = p
		for _, err := range b.checkFactRefs(where, od.When) {
			bad(err)
		}
	}
}
