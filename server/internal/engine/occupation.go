package engine

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"cestlavie/server/content"
)

type JobOffer struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Pursuit string `json:"pursuit"`
	Sector  string `json:"sector"`
	// The board's detail (jobsearch.go): the rank the job starts at, its yearly pay (real money), the change in
	// percent against the current pay (Compared is false while unemployed), and the one reason it is offered.
	Rank      int     `json:"rank,omitempty"`
	RankName  string  `json:"rank_name,omitempty"`
	Pay       float64 `json:"pay,omitempty"`
	PayChange int     `json:"pay_change,omitempty"`
	Compared  bool    `json:"compared,omitempty"`
	Reason    string  `json:"reason,omitempty"`
}

// OccupationView identifies the current Occupation and rank.
type OccupationView struct {
	ID   string `json:"id"`
	Rank string `json:"rank"`
}

type WorkView struct {
	Occupation     string           `json:"occupation,omitempty"`
	OccupationName string           `json:"occupation_name,omitempty"`
	Outfit         string           `json:"-"` // RPC presentation metadata, excluded from replay JSON
	Rank           string           `json:"rank,omitempty"`
	RankName       string           `json:"rank_name,omitempty"`
	Offers         []JobOffer       `json:"offers,omitempty"`
	Retired        bool             `json:"retired,omitempty"`
	Credentials    []CredentialView `json:"credentials,omitempty"`
	Focus          string           `json:"focus,omitempty"`
	// Searched is true once the Life has looked for work in the displayed year (once a year, either way).
	Searched bool `json:"searched,omitempty"`
	// Office is the Office held (ADR 0017), nil without one.
	Office *OfficeView `json:"office,omitempty"`
	// InsuredYears are the years of social insurance paid in; Uninsured marks a held Occupation that pays none
	// (ADR 0034).
	InsuredYears int  `json:"insured_years,omitempty"`
	Uninsured    bool `json:"uninsured,omitempty"`
	// Presentation of the age-banded Focus set, excluded from replay JSON.
	ActiveFocus  string        `json:"-"`
	FocusOptions []FocusOption `json:"-"`
	FocusStatus  string        `json:"-"`
}

type employment struct {
	job           *content.Occupation
	rank          int
	since         int
	hired         int
	retired       bool
	lastJob       *content.Occupation // the Occupation held before retiring, named on the Work view and the Life record
	lastRank      int
	pensionCut    float64    // the share of the pension lost by retiring before the legal age (late_life.retirement)
	partTime      bool       // keeps the job at late_life.retirement.part_time_share of the pay
	offers        []JobOffer // set while the corresponding Decision is pending
	searching     bool
	nextOfferYear int
}

// Occupation returns the current Occupation and rank, or empty IDs when unemployed.
func (l *Life) Occupation() OccupationView {
	if job := l.work.job; job != nil {
		return OccupationView{ID: job.ID, Rank: job.Ranks[l.work.rank].ID}
	}
	return OccupationView{}
}

func (l *Life) Work() WorkView {
	w := WorkView{Offers: slices.Clone(l.work.offers), Retired: l.work.retired, Focus: l.focus, Searched: l.searchedIn(l.money.Year),
		InsuredYears: l.insuredYears}
	if job := l.work.job; job != nil && !job.Insured() && !l.office.held() && l.retirement(l.money.Year).Covers != content.CoversAll {
		w.Uninsured = true
	}
	w.ActiveFocus, w.FocusOptions, w.FocusStatus = l.focusView()
	w.Office = l.OfficeHeld()
	if job := l.work.job; job != nil {
		held := l.Occupation()
		w.Occupation, w.OccupationName = held.ID, job.Name
		w.Outfit = job.Outfit
		w.Rank, w.RankName = held.Rank, job.Ranks[l.work.rank].Name
		// A soldier who holds an army Office goes by it: a Chief of Staff is not a major (2026-12-02 playtest: the
		// officer's ladder tops out at Thiếu tá, the army Offices begin at colonel or a division).
		if l.office.held() && l.office.track == content.TrackArmy && (job.ID == "army_service" || job.ID == "military_officer") {
			w.RankName = l.office.office().Title
		}
	} else if last := l.work.lastJob; l.work.retired && last != nil {
		w.OccupationName, w.RankName = last.Name, last.Ranks[l.work.lastRank].Name // shown as retired from it
	}
	if len(l.credentials) > 0 {
		env := l.workEnv(l.year)
		top := 0 // the highest rung of the schooling ladder held: lower rungs are not listed
		for id := range l.credentials {
			top = max(top, l.c.Credential(id).Level)
		}
		for _, c := range l.c.Credentials {
			if forged, held := l.credentials[c.ID]; held && (c.Level == 0 || c.Level == top) {
				w.Credentials = append(w.Credentials, CredentialView{ID: c.ID, Name: c.Name, Recognised: env.Credentials[c.ID], Forged: forged})
			}
		}
	}
	return w
}

// WorkOptions lists the Occupations available for direct applications and Credentials on offer.
func (l *Life) WorkOptions() ([]JobOffer, []CredentialView) {
	env := l.workEnv(l.year)
	var jobs []JobOffer
	if env.Age >= adultAge && !l.work.retired && l.confinement() == "" {
		for _, o := range l.c.Occupations {
			if o != l.work.job && o.CanApply(env) {
				jobs = append(jobs, JobOffer{ID: o.ID, Name: o.Name, Pursuit: o.Pursuit, Sector: o.Sector})
			}
		}
	}
	var credentials []CredentialView
	if env.Age >= 14 {
		for _, c := range l.c.Credentials {
			if !c.Academic && c.Recognised(env) {
				credentials = append(credentials, CredentialView{ID: c.ID, Name: c.Name, Recognised: true})
			}
		}
	}
	return jobs, credentials
}

// WorkAction encodes a dated player action in the choice log.
func WorkAction(year int, kind, target string) string {
	return fmt.Sprintf("work:%d:%s:%s", year, kind, target)
}

func isWorkAction(action string) bool { return strings.HasPrefix(action, "work:") }

// ApplyWorkAction applies a selection made at the displayed year.
func (l *Life) ApplyWorkAction(action string) ([]Entry, error) {
	if l.investment.decision != nil {
		return nil, fmt.Errorf("the investment card is still pending")
	}
	parts := strings.Split(action, ":")
	if len(parts) != 4 || parts[0] != "work" {
		return nil, fmt.Errorf("invalid work action %q", action)
	}
	at, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid work action year %q", parts[1])
	}
	if err := l.advanceToWorkYear(at); err != nil {
		return nil, err
	}
	kind, target := parts[2], parts[3]
	switch kind {
	case studyCredentialAction, "night_school", "buy", "forge":
		return l.acquireCredential(at, kind, target)
	}
	if at-l.birthYear < adultAge || l.work.retired {
		return nil, fmt.Errorf("work actions at %d need a Life of %d or more, not retired (age %d)", at, adultAge, at-l.birthYear)
	}
	if l.confinement() != "" {
		return nil, fmt.Errorf("a confined Life holds no job board (ADR 0015)")
	}
	switch kind {
	case "accept":
		if len(l.work.offers) == 0 {
			return nil, fmt.Errorf("there is no pending job offer")
		}
		return l.Choose(jobChoicePrefix + target)
	case "search":
		entry, err := l.startJobSearch(at)
		if err != nil {
			return nil, err
		}
		return []Entry{entry}, nil
	case "apply":
		job := l.c.Occupation(target)
		if job == nil || job == l.work.job || !job.CanApply(l.workEnv(at)) {
			return nil, fmt.Errorf("Occupation %q is unavailable", target)
		}
		if l.applicationYear == at {
			return nil, fmt.Errorf("the Life has already applied this year")
		}
		l.applicationYear = at
		odds := 0.20 + float64(l.skills[job.Skill])*0.004
		// A degree and a calling count at the door too (playtest 2026-12-01: a graduate in economics was turned
		// away from the civil service twice and stayed out of work for nine years).
		switch l.facts["edu"] {
		case "bachelor", "master", "doctorate":
			odds += 0.15
		case "upper", "vocational":
			odds += 0.05
		}
		if job.Pursuit != "" && (job.Pursuit == l.main || job.Pursuit == l.second) {
			odds += 0.10
		}
		if l.workRand(at, 0xd1b54a32d192ed03).Float64() >= odds {
			return []Entry{{EventID: "application_declined", Text: "Nơi bạn tìm đến không nhận bạn."}}, nil
		}
		e := l.takeJob(job, l.startRank(job, l.workEnv(at)), at)
		l.leaveSchoolForWork(&e)
		return []Entry{e}, nil
	case "quit":
		// Leaving a job of one's own will (2026-12-01 playtest: the owner of a leading firm stayed a foreman until
		// the pension age, its owner's share halved by the job, for want of a way to leave it).
		if l.work.job == nil {
			return nil, fmt.Errorf("the Life holds no job")
		}
		if len(l.work.offers) != 0 {
			l.finishChoice()
		}
		l.quitJob()
		return []Entry{{EventID: "job_quit", Text: "Bạn nghỉ việc."}}, nil
	case "retire":
		if at-l.birthYear < l.retirement(at).Age {
			return nil, fmt.Errorf("this Life has not reached retirement age")
		}
		if len(l.work.offers) != 0 {
			l.finishChoice()
		}
		l.work = employment{retired: true, lastJob: l.work.job, lastRank: l.work.rank}
		l.pensionTerr = l.terr
		l.plans = append(l.plans, plan{event: content.MilestoneRetired, year: at + 1})
		text := "Bạn nghỉ hưu."
		if line := l.noPensionLine(); line != "" {
			text += " " + line
		}
		return []Entry{{EventID: "retirement", Text: text}}, nil
	default:
		return nil, fmt.Errorf("unknown work action %q", kind)
	}
}

func (l *Life) advanceToWorkYear(at int) error {
	if l.status == Dead || at < l.year-1 || at < l.birthYear {
		return fmt.Errorf("year %d is unavailable", at)
	}
	for l.status == Running && l.year <= at {
		l.step()
	}
	if l.status == Dead {
		return fmt.Errorf("the Life ended before %d", at)
	}
	if l.status == Deciding && l.year != at {
		// Said plainly (2026-12-01 playtest: "cannot act" read as a ban, not as a card waiting for its answer).
		return fmt.Errorf("a card of %d waits for an answer before %d can be acted on", l.year, at)
	}
	return nil
}

// takeJob starts job at rank (startRank: experience and a job lost after a promotion count).
func (l *Life) takeJob(job *content.Occupation, rank, year int) Entry {
	if len(l.work.offers) != 0 {
		l.finishChoice()
	}
	l.work = employment{job: job, rank: rank, since: year + 1, hired: year + 1}
	l.resume = resumeRank{}
	return Entry{EventID: "job_accepted", Title: job.Name, Text: "Bạn nhận việc.",
		Explanation: "Bạn đáp ứng các điều kiện để bắt đầu công việc này."}
}

const (
	jobChoicePrefix    = "job:"
	jobOfferRetryYears = 6
)

// jobOfferCard opens the job board when a search or a referral found work, or now and then while unemployed. A
// search or referral that finds no offer the Life would take writes the line saying so instead.
func (l *Life) jobOfferCard() (*Decision, []Entry) {
	if l.Age() < adultAge || l.work.retired || l.confinement() != "" ||
		!l.work.searching && (l.work.job != nil || l.year < l.work.nextOfferYear || l.Age() >= l.retirement(l.year).Age ||
			len(l.investment.businesses) > 0 || l.inSchool() && l.facts["field"] != "") {
		// Nobody comes offering work past the retirement age, nor to the owner of a business (2026-11-30 playtest: the
		// owner of two companies was offered net mending), nor to a student in a course of its field (2026-12-01
		// playtest: an officer cadet in barracks was offered field work, and taking it left the school; a school-leaver
		// of 18, still `enrolled` until the flag lapses, keeps its offers): only a search of the Life's own does.
		return nil, nil
	}
	ev := l.c.Event(content.JobOfferID)
	if ev == nil {
		return nil, nil
	}
	searched := l.work.searching
	offers := l.drawOffers(l.year)
	l.work.searching = false
	if len(offers) == 0 || !searched && len(offers) < 2 {
		if !searched {
			return nil, nil
		}
		why := l.c.JobSearch.NoneWhy
		if l.work.job != nil {
			why = l.c.JobSearch.NoBetterWhy
		}
		return nil, []Entry{l.jobSearchFailed(why)}
	}
	l.work.offers = offers
	return l.jobOfferDecision(ev, l.picture(ev.Scene)), nil
}

// jobRisk is the risk label of a job on the board: an illegal (dark) trade is high, a grey one medium, the rest low.
func jobRisk(o *content.Occupation) string {
	switch {
	case o == nil:
		return RiskLow
	case o.Kind == "dark":
		return RiskHigh
	case o.Kind == "grey":
		return RiskMedium
	}
	return RiskLow
}

func (l *Life) jobOfferDecision(ev *content.Event, picture *Picture) *Decision {
	choices := make([]ChoiceOption, 0, len(l.work.offers)+1)
	for _, offer := range l.work.offers {
		choices = append(choices, ChoiceOption{ID: jobChoicePrefix + offer.ID, Label: offer.Name, Risk: jobRisk(l.c.Occupation(offer.ID)), Offer: &offer})
	}
	decline := ev.Choices[0]
	choices = append(choices, ChoiceOption{ID: decline.ID, Label: decline.Label, Risk: l.riskOf(decline.Outcomes), Effects: outcomeHints(l.env(), decline.Outcomes)})
	return &Decision{EventID: ev.ID, Title: ev.Title, Text: ev.Text, Choices: choices, Picture: picture}
}

func (l *Life) chooseJobOffer(choiceID string) ([]Entry, error) {
	if choiceID == content.JobDeclineID {
		ev := l.c.Event(content.JobOfferID)
		entry := l.resolve(ev.ID, "", ev.Choices[0].Outcomes, true)
		l.work.offers = nil
		// Leave some room for other Life cards before offering work again.
		l.work.nextOfferYear = l.year + jobOfferRetryYears
		l.finishChoice()
		return []Entry{entry}, nil
	}
	id, ok := strings.CutPrefix(choiceID, jobChoicePrefix)
	if i := slices.IndexFunc(l.work.offers, func(offer JobOffer) bool { return offer.ID == id }); ok && i >= 0 {
		env := l.workEnv(l.year)
		if job := l.c.Occupation(id); job != nil && job.Available(env) {
			rank := l.work.offers[i].Rank
			if rank >= len(job.Ranks) || !job.Ranks[rank].Available(env) {
				rank = l.startRank(job, env)
			}
			e := l.takeJob(job, rank, l.year)
			l.leaveSchoolForWork(&e)
			return []Entry{e}, nil
		}
	}
	return nil, fmt.Errorf("job offer choice %q is unavailable", choiceID)
}

func (l *Life) workEnv(year int) content.Env {
	env := l.env()
	env.Year, env.Age, env.Polity = year, year-l.birthYear, l.terr.PolityAt(year).ID
	if year != l.year {
		env.Credentials, env.Held = nil, nil
		l.setWorkEnv(&env)
	}
	return env
}

func (l *Life) workRand(year int, stream uint64) *rand.Rand {
	return rand.New(rand.NewPCG(l.seed^stream, uint64(year)+stream))
}

func (l *Life) retirement(year int) content.RetirementRule { return l.retirementIn(l.terr, year) }

// retirementIn is the retirement rule of a Territory's Polity in the year.
func (l *Life) retirementIn(terr *content.Territory, year int) content.RetirementRule {
	polity := terr.PolityAt(year).ID
	for _, r := range l.c.Retirement {
		if r.Polity == polity && year >= r.From && year <= r.To {
			if r.FemaleAge > 0 && l.origin.Sex == "female" {
				r.Age = r.FemaleAge
			}
			return r
		}
	}
	return content.RetirementRule{Age: 65}
}

func (l *Life) advanceWork() []Entry {
	job := l.work.job
	if job == nil {
		return nil
	}
	rank := &job.Ranks[l.work.rank]
	for stat, delta := range rank.Growth.Stats {
		l.apply(stat, delta)
	}
	for skill, delta := range rank.Growth.Skills {
		l.growSkill(skill, delta)
	}
	if l.work.rank+1 == len(job.Ranks) {
		return nil
	}
	next := &job.Ranks[l.work.rank+1]
	years := l.year - l.work.since + 1
	if years < next.MinYears {
		return nil
	}
	env := l.env()
	if !next.Available(env) {
		return nil
	}
	odds := 0.08 + float64(env.Skills[job.Skill])*0.004 + float64(env.Relations)*0.002 +
		float64(years-next.MinYears)*0.045 + float64(env.Alive[content.RolePatron])*0.04
	if job.Kind == "dark" {
		odds -= float64(env.Heat) * 0.003
	}
	if l.workRand(l.year, 0x165667b19e3779f9).Float64() >= min(0.95, max(0.02, odds)) {
		return nil
	}
	l.work.rank++
	l.work.since = l.year + 1
	return []Entry{{EventID: "job_promotion", Title: next.Name, Text: "Bạn được thăng bậc.",
		Explanation: "Kỹ năng, thâm niên và các mối quan hệ góp phần vào cơ hội thăng bậc."}}
}

func (l *Life) changeEmployment(effect string, entry *Entry) {
	if effect == "search" {
		l.searchWork()
		return
	}
	if l.work.job == nil || effect == "" {
		return
	}
	if effect == "demote" && l.work.rank > 0 {
		l.work.rank--
		l.work.since = l.year + 1
		entry.Text += " Bạn bị giáng bậc."
		return
	}
	if effect == "quit" {
		l.quitJob()
		return
	}
	if effect == "dismiss" {
		if l.work.rank > 0 {
			l.resume = resumeRank{job: l.work.job.ID, rank: l.work.rank - 1}
		}
		l.work = employment{}
		l.plans = append(l.plans, plan{event: content.MilestoneJobLost, year: l.year + 1, until: l.year + 2})
		entry.Text += " Bạn mất việc."
	}
}

// quitJob leaves the job held of the Life's own will (a business owner who runs it full time): no "job lost" line,
// and the Life may come back to the same Occupation at the same rank.
func (l *Life) quitJob() {
	if l.work.job == nil {
		return
	}
	l.resume = resumeRank{job: l.work.job.ID, rank: l.work.rank}
	l.work = employment{nextOfferYear: l.year + jobOfferRetryYears}
}

// leaveJobForSchool: an adult who starts full-time study (a card set the enrolment fact) leaves the job held, and
// may come back to it later at the same rank. Evening classes and open universities are taken beside a job.
func (l *Life) leaveJobForSchool(eventID string, entry *Entry) {
	if l.work.job == nil || l.Age() < adultAge-1 ||
		strings.HasPrefix(eventID, "school_open") || strings.HasPrefix(eventID, "school_back") || strings.HasPrefix(eventID, "adult_") ||
		strings.HasSuffix(eventID, "_parttime") { // an evening master's for employees (2026-12-02 playtest)
		return
	}
	l.resume = resumeRank{job: l.work.job.ID, rank: l.work.rank}
	l.work = employment{}
	entry.Text += " Bạn nghỉ việc để đi học."
}

// leaveSchoolForWork ends the schooling of an adult who takes a job found on its own or offered: a day course and a
// full-time job do not go together (2026-11-30: a Life that left work to study, then found a job, stayed enrolled and
// kept its school cards). An evening class (an adult_ card planned) goes on beside the job, as leaveJobForSchool
// lets it.
func (l *Life) leaveSchoolForWork(entry *Entry) {
	if !l.inSchool() || l.Age() < adultAge-1 {
		return
	}
	if slices.ContainsFunc(l.plans, func(p plan) bool { return strings.HasPrefix(p.event, "adult_") }) {
		return
	}
	l.plans = slices.DeleteFunc(l.plans, func(p plan) bool { return strings.HasPrefix(p.event, "school_") })
	l.setFacts(&content.FactHook{Clear: []string{factEnrolled}})
	entry.Text += " Bạn bỏ dở việc học để đi làm."
}

// hookJoin applies a `join` hook: the Life takes the Occupation at the named rank, or the highest rank below it
// that is open to it now, as an accepted offer would. Nothing happens when the Occupation is closed to the Life.
func (l *Life) hookJoin(h *content.JoinHook, entry *Entry) {
	if h == nil {
		return
	}
	job := l.c.Occupation(h.Occupation)
	env := l.env()
	if job == nil || !job.CanApply(env) {
		return
	}
	rank := 0
	for i, r := range job.Ranks {
		if r.ID == h.Rank {
			rank = i
		}
	}
	for rank > 0 && !job.Ranks[rank].Available(env) {
		rank--
	}
	if !job.Ranks[rank].Available(env) {
		return
	}
	l.takeJob(job, rank, l.year)
	name := []rune(job.Ranks[rank].Name)
	name[0] = unicode.ToLower(name[0])
	entry.Text += " Bạn trở thành " + string(name) + "."
}

func (l *Life) transferEmployment(year int, entry *Entry) {
	job := l.work.job
	if job == nil && len(l.work.offers) == 0 {
		return
	}
	env := l.workEnv(year)
	if job != nil { // the employer stays behind: the Life looks for work again where it lands
		l.work = employment{offers: l.work.offers}
		entry.Text += " Ở nơi mới, bạn phải tìm việc lại từ đầu."
	}
	if len(l.work.offers) != 0 {
		l.work.offers = slices.DeleteFunc(l.work.offers, func(offer JobOffer) bool {
			return !l.c.Occupation(offer.ID).Available(env)
		})
		l.cur.Decision = l.jobOfferDecision(l.c.Event(content.JobOfferID), l.cur.Decision.Picture)
	}
}

// IsZero lets omitzero ignore the presentation-only Focus fields, so a Life's replay JSON is unchanged by them.
func (w WorkView) IsZero() bool {
	w.ActiveFocus, w.FocusOptions, w.FocusStatus = "", nil, ""
	return reflect.ValueOf(w).IsZero()
}
