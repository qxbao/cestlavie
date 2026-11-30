package content

import "slices"

// The work of the people around a Life and the shared purse of a marriage (ADR 0023). Every rate is content
// (life.yml `figures.work`); the engine draws from each Figure's own stream (engine kinwork.go).

// Figure work states besides an Occupation id.
const (
	WorkHomemaker  = "homemaker"
	WorkUnemployed = "unemployed"
	WorkStudent    = "student"
	WorkRetired    = "retired"
)

// WorkShare is a share from a year on (the last row at or before the year applies).
type WorkShare struct {
	From   int     `yaml:"from"`
	Female float64 `yaml:"female"`
	Male   float64 `yaml:"male"`
}

// FigureWork is life.yml `figures.work`.
type FigureWork struct {
	SchoolAge int `yaml:"school_age"` // a child is a pupil from this age
	WorkAge   int `yaml:"work_age"`   // an adult works (or stays at home, studies) from this age
	// StudyUntil is the last age a young adult may still be studying; Study the share who do, by year.
	StudyUntil int         `yaml:"study_until"`
	Study      []WorkShare `yaml:"studying"`
	// Homemaker is the share of adults who keep the home instead of working, by year and sex.
	Homemaker []WorkShare `yaml:"homemaker"`
	// CredentialWeight scales the draw weight of an Occupation that asks for a Credential (a doctor is rarer than a
	// farmhand); Exclude lists Occupations no Figure is drawn into (conscription).
	CredentialWeight float64  `yaml:"credential_weight"`
	Exclude          []string `yaml:"exclude"`
	// DarkShare is the chance that a job drawn for a Figure is one of the dark or grey Occupations open to it
	// (a smuggler, a bookmaker), drawn among them alone; the rest come by the sector shares from the bright ones.
	DarkShare float64 `yaml:"dark_share"`
	// RankYears multiplies the min_years of each rank: the years a Figure works before taking the next rank.
	RankYears float64 `yaml:"rank_years"`
	// Yearly chances of a working Figure: a new job, a lost job; of a Figure out of work: finding one.
	ChangeChance float64 `yaml:"change_chance"`
	LoseChance   float64 `yaml:"lose_chance"`
	FindChance   float64 `yaml:"find_chance"`
	RetireAge    int     `yaml:"retire_age"` // where no retirement rule of the Polity applies
	// PaySpread: a Figure's pay is the rank's income × a factor drawn in [1−spread, 1+spread] at each new job.
	PaySpread float64 `yaml:"pay_spread"`
	// DivorceShare is the part of the growth of the net worth since the wedding that the ex takes at a divorce.
	DivorceShare float64 `yaml:"divorce_share"`
	// Labels name the states other than an Occupation (Vietnamese, shown in the roster and on prospects).
	Labels map[string]string `yaml:"labels"`
	// Texts are ledger lines; {name} is the spouse, {job} the new work.
	Texts FigureWorkTexts `yaml:"texts"`
}

// FigureWorkTexts are the ledger lines about the spouse's work and the divorce.
type FigureWorkTexts struct {
	SpouseNewJob  string `yaml:"spouse_new_job"`
	SpouseLostJob string `yaml:"spouse_lost_job"`
	SpouseRetired string `yaml:"spouse_retired"`
	Divorce       string `yaml:"divorce"`
}

// ShareAt is the share for sex in year.
func ShareAt(rows []WorkShare, year int, sex string) float64 {
	share := 0.0
	for _, r := range rows {
		if year >= r.From {
			share = r.Male
			if sex == "female" {
				share = r.Female
			}
		}
	}
	return share
}

// OpenTo reports whether the Occupation's own condition holds in env (its Credentials are not checked).
func (o *Occupation) OpenTo(env Env) bool { return matches(o.program, env) }

func (b *Bundle) checkFigureWork(w *FigureWork, bad func(string, ...any)) {
	if w == nil {
		return
	}
	if w.SchoolAge < 0 || w.WorkAge <= w.SchoolAge || w.StudyUntil < w.WorkAge || w.RankYears <= 0 || w.RetireAge <= w.WorkAge {
		bad("figures.work: school_age < work_age <= study_until, rank_years > 0 and retire_age > work_age")
	}
	for _, p := range []float64{w.CredentialWeight, w.DarkShare, w.ChangeChance, w.LoseChance, w.FindChance, w.PaySpread, w.DivorceShare} {
		if p < 0 || p > 1 {
			bad("figures.work: chances, weights, pay_spread and divorce_share lie in [0,1]")
		}
	}
	for _, rows := range [][]WorkShare{w.Study, w.Homemaker} {
		for i, r := range rows {
			if r.Female < 0 || r.Female > 1 || r.Male < 0 || r.Male > 1 || i > 0 && r.From <= rows[i-1].From {
				bad("figures.work: share rows need ascending from years and shares in [0,1]")
			}
		}
	}
	for _, s := range []string{WorkHomemaker, WorkUnemployed, WorkStudent, WorkRetired} {
		if w.Labels[s] == "" {
			bad("figures.work.labels[%s] is missing", s)
		}
	}
	for _, id := range w.Exclude {
		if b.occupations != nil && b.occupations[id] == nil {
			bad("figures.work.exclude: unknown Occupation %q", id)
		}
	}
	if slices.Contains([]string{w.Texts.SpouseNewJob, w.Texts.SpouseLostJob, w.Texts.SpouseRetired, w.Texts.Divorce}, "") {
		bad("figures.work.texts: every line is needed")
	}
}
