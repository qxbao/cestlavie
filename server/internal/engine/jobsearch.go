package engine

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"cestlavie/server/content"
)

// The job search (occupations.yml `job_search`). The "Tìm việc" button and the free spend row start the same search,
// once a year: a ledger line at once, then the next year either the job board or one line naming why nothing was
// found. The board's offers carry their rank, pay, the change against the current pay and one reason.

const (
	jobSearchStartID  = "job_search_start"
	jobSearchFailedID = "job_search_failed"
	jobSearchStream   = 0x9e6c63d0676a9a99
	jobReasonStream   = 0x5851f42d4c957f2d
	jobOfferStream    = 0xc6bc279692b5cc83
)

// searchedIn reports whether the Life started a job search in year.
func (l *Life) searchedIn(year int) bool { return l.jobSearchYear != 0 && l.jobSearchYear == year }

// jobID is the id of the Occupation held ("" without one).
func (l *Life) jobID() string {
	if l.work.job == nil {
		return ""
	}
	return l.work.job.ID
}

// canSearchWork reports whether a job search can start in year at.
func (l *Life) canSearchWork(at int) bool {
	return at-l.birthYear >= adultAge && !l.work.retired && l.confinement() == "" && !l.searchedIn(at) && len(l.work.offers) == 0
}

// startJobSearch starts the search of year at; resolveJobSearch settles it the year after.
func (l *Life) startJobSearch(at int) (Entry, error) {
	if !l.canSearchWork(at) {
		return Entry{}, fmt.Errorf("the Life cannot look for work in %d", at)
	}
	l.jobSearchYear, l.jobSearchFrom = at, l.jobID()
	return Entry{EventID: jobSearchStartID, Text: l.c.JobSearch.StartText}, nil
}

// resolveJobSearch settles last year's search: a success opens the job board this year (jobOfferCard), a failure
// writes the line with the strongest reason against it.
func (l *Life) resolveJobSearch() []Entry {
	if l.jobSearchYear == 0 || l.jobSearchYear != l.year-1 || l.work.retired || l.work.searching || len(l.work.offers) != 0 {
		return nil
	}
	if l.work.job != nil && l.work.job.ID != l.jobSearchFrom && l.work.hired >= l.jobSearchYear {
		return nil // another job taken since the search (an application in the same year) ends it: no "not found" line
	}
	env := l.workEnv(l.year)
	chance, why := l.c.JobSearch.Chance(env)
	if l.workRand(l.year, jobSearchStream).Float64() < chance {
		l.work.searching = true
		return nil
	}
	return []Entry{l.jobSearchFailed(why)}
}

func (l *Life) jobSearchFailed(why string) Entry {
	r := &l.c.JobSearch
	return Entry{EventID: jobSearchFailedID, Title: r.FailTitle, Text: strings.ReplaceAll(r.FailText, "{why}", why)}
}

// startRank is the rank a new job in job starts at: years already spent in it or in a related trade count (never up
// to the top rank, which is earned in place), and so does the step a Life fell back to after losing it above the
// lowest step.
func (l *Life) startRank(job *content.Occupation, env content.Env) int {
	rank := 0
	if l.resume.job == job.ID && l.resume.rank < len(job.Ranks) && job.Ranks[l.resume.rank].Available(env) {
		rank = l.resume.rank
	}
	years, need := 0, 0
	for _, o := range l.c.Occupations {
		if related(job, o) {
			years += l.investment.tradeYears[o.ID]
		}
	}
	for r := 1; r < len(job.Ranks)-1; r++ {
		need += job.Ranks[r].MinYears
		if years < need || !job.Ranks[r].Available(env) {
			break
		}
		rank = max(rank, r)
	}
	return rank
}

// payOf is the yearly pay of job at rank in the current Territory-year, the way openMoneyYear computes a wage.
func (l *Life) payOf(job *content.Occupation, rank int) float64 {
	base := 50
	if l.money.HouseholdIncome {
		base = birthIncomeRank(l.origin.IncomeFifth)
	}
	return l.market.incomeAtRank(base) * job.Ranks[rank].Income * (0.9 + float64(l.skills[job.Skill])/500)
}

// related reports whether the trades of a and b are close enough for years in one to count in the other.
func related(a, b *content.Occupation) bool {
	return a == b || a.Skill == b.Skill && a.Sector == b.Sector
}

const (
	offerOther = iota
	offerTrade // the same or a related trade as a past Occupation, or a step up in the current one
	offerField // needs a Credential the Life holds
)

type offerDraft struct {
	offer  JobOffer
	kind   int
	level  int  // the schooling level of the Credential behind an offerField offer
	better bool // pays at least min_raise more than the current job, or starts at a higher rank
	// reserved is the reason of a seat job_search.reserved keeps for this offer ("" when none does).
	reserved string
}

// reservedFor is the reason of the job_search.reserved seat a fact of the Life keeps for o ("" when none does).
func (l *Life) reservedFor(o *content.Occupation) string {
	for _, r := range l.c.JobSearch.Reserved {
		if _, held := l.facts[r.Fact]; held && r.Occupation == o.ID {
			return r.Reason
		}
	}
	return ""
}

// drawOffers draws the job board: 2–4 offers by the Territory-year's sector shares, with at least one in the same or
// a related trade when the Life has worked before and one in the field of a Credential it holds. While employed only
// offers paying no more than job_search.max_cut less come, and one paying at least min_raise more (or starting at
// a higher rank) leads the board when there is one.
func (l *Life) drawOffers(year int) []JobOffer {
	env := l.workEnv(year)
	rules := &l.c.JobSearch
	current := 0.0
	if job := l.work.job; job != nil {
		current = l.payOf(job, l.work.rank)
		if l.work.partTime {
			current *= l.c.Life.LateLife.Retirement.PartTimeShare
		}
	}
	var pool []offerDraft
	cloistered := false
	if p := l.c.Pursuit(l.main); p != nil {
		cloistered = p.Cloistered
	}
	for _, o := range l.c.Occupations {
		// A cloistered Life is offered no hired work, legal or not: no Occupation is a temple post, so only a step up in
		// the job it already holds comes (playtest 2026-12-03: a monk was offered poaching).
		if cloistered && o != l.work.job {
			continue
		}
		// Town has no land to work (moveWithin drops a farm job on the move): a Life living there is not offered one,
		// born there or not (2026-12-02 playtest: a Saigon boarding-house child was offered hired field work).
		if l.residenceKind == "urban" && o.Sector == "agriculture" && o != l.work.job {
			continue
		}
		rank := 0
		if o == l.work.job { // a post one step up in the same trade, elsewhere
			rank = l.work.rank + 1
			if rank >= len(o.Ranks) || !o.Available(env) || !o.Ranks[rank].Available(env) {
				continue
			}
		} else if o.Available(env) {
			rank = l.startRank(o, env)
		} else {
			continue
		}
		d := offerDraft{offer: JobOffer{ID: o.ID, Name: o.Name, Pursuit: o.Pursuit, Sector: o.Sector,
			Rank: rank, RankName: o.Ranks[rank].Name, Pay: l.payOf(o, rank)}}
		if o != l.work.job {
			d.reserved = l.reservedFor(o)
		}
		if current > 0 {
			if d.reserved == "" && d.offer.Pay < current*(1-rules.MaxCut) && rank <= l.work.rank {
				continue
			}
			d.better = rank > l.work.rank || d.offer.Pay >= current*(1+rules.MinRaise)
			d.offer.Compared = true
			d.offer.PayChange = int(math.Round((d.offer.Pay/current - 1) * 100))
		}
		l.offerReason(o, &d, env)
		pool = append(pool, d)
	}

	rng := l.workRand(year, jobOfferStream)
	limit := 2 + rng.IntN(3)
	offers := make([]JobOffer, 0, limit)
	take := func(i int) {
		offers = append(offers, pool[i].offer)
		pool = slices.Delete(pool, i, i+1)
	}
	if current > 0 { // a search while employed is for something better: one such offer leads when there is one
		var better []int
		for i, d := range pool {
			if d.better {
				better = append(better, i)
			}
		}
		if len(better) != 0 {
			take(better[rng.IntN(len(better))])
		}
	}
	// A seat a fact keeps (the civil-service exam passed: the civil service, playtest 2026-12-07) is always on the
	// board, whatever the draw: the card that set the fact promised the post.
	for i := 0; i < len(pool); {
		if d := pool[i]; d.reserved != "" {
			pool[i].offer.Reason = d.reserved
			take(i)
			continue
		}
		i++
	}
	for _, kind := range []int{offerTrade, offerField} {
		var picks []int
		for i, d := range pool {
			// The field slot takes any offer a held Credential opens, a related trade's included.
			if d.kind != kind && !(kind == offerField && d.level > 0) {
				continue
			}
			if len(picks) != 0 && d.level > pool[picks[0]].level {
				picks = picks[:0] // the field of the highest Credential held comes first
			}
			if len(picks) == 0 || d.level == pool[picks[0]].level {
				picks = append(picks, i)
			}
		}
		if len(picks) != 0 && len(offers) < limit {
			take(picks[rng.IntN(len(picks))])
		}
	}
	// One offer in the trade of the main Pursuit when one is open: a Life that set out on a path is told where it
	// leads (2026-12-02 playtest: a gang Pursuit of fifty years never saw the gang on its board).
	if p := l.c.Pursuit(l.main); p != nil && len(offers) < limit {
		var picks []int
		for i, d := range pool {
			if d.offer.Pursuit == p.ID {
				picks = append(picks, i)
			}
		}
		if len(picks) != 0 {
			i := picks[rng.IntN(len(picks))]
			if pool[i].offer.Reason == "" {
				pool[i].offer.Reason = strings.ReplaceAll(l.c.JobSearch.Reasons.Pursuit, "{pursuit}", strings.ToLower(p.Name))
			}
			take(i)
		}
	}
	s := l.terr.At(year).Sectors
	shares := [3]float64{s.Agriculture, s.Industry, s.Services}
	lean := sectorLean(l.residenceKind, l.kindChosen)
	for i := range shares {
		shares[i] *= lean[i]
	}
	sectorIndex := func(sector string) int {
		return max(0, slices.Index([]string{"agriculture", "industry", "services"}, sector))
	}
	for len(offers) < limit && len(pool) != 0 {
		var weights [3]float64
		var total float64
		for _, d := range pool {
			if i := sectorIndex(d.offer.Sector); weights[i] == 0 {
				weights[i] = max(0.000001, shares[i])
			}
		}
		for _, w := range weights {
			total += w
		}
		draw := rng.Float64() * total
		sector := 0
		for i, weight := range weights {
			if weight == 0 {
				continue
			}
			sector = i
			if draw < weight {
				break
			}
			draw -= weight
		}
		var picks []int
		for i, d := range pool {
			if sectorIndex(d.offer.Sector) == sector {
				picks = append(picks, i)
			}
		}
		take(picks[rng.IntN(len(picks))])
	}

	// The offers with no reason of their own: one through people the Life knows when it has the Relations, the
	// others because their sector is the largest employer of the Territory-year, or because a place needs hands.
	why := l.workRand(year, jobReasonStream)
	referred := false
	top := 0
	for i := range shares {
		if shares[i] > shares[top] {
			top = i
		}
	}
	for i := range offers {
		o := &offers[i]
		switch {
		case o.Reason != "":
		case !referred && l.stats.Relations >= rules.ReferralRelations && why.Float64() < 0.5:
			o.Reason, referred = rules.Reasons.Referral, true
		case sectorIndex(o.Sector) == top:
			o.Reason = strings.ReplaceAll(rules.Reasons.Sector, "{sector}", rules.Sectors[o.Sector])
		default:
			o.Reason = rules.Reasons.Vacancy
		}
	}
	return offers
}

// offerReason gives an offer its own reason: a step up in the current trade, years in the same or a related trade
// (the longest), or a Credential the job asks for that the Life holds.
func (l *Life) offerReason(o *content.Occupation, d *offerDraft, env content.Env) {
	r := &l.c.JobSearch.Reasons
	if o == l.work.job {
		d.kind, d.offer.Reason = offerTrade, r.RankUp
		return
	}
	needs := slices.Clone(o.Credentials)
	for _, rank := range o.Ranks {
		needs = append(needs, rank.Credentials...)
	}
	best := ""
	for _, id := range needs {
		if _, held := l.credentials[id]; held && env.Credentials[id] && (best == "" || l.c.Credential(id).Level > l.c.Credential(best).Level) {
			best = id
		}
	}
	if best != "" {
		// Kept on a related trade too, so the board's field slot still sees it (2026-12-01 playtest: a conscript who
		// had graduated from officer school was never offered the officer's post, a trade related to its service).
		d.level = l.c.Credential(best).Level
	}
	var past *content.Occupation
	for _, p := range l.c.Occupations {
		if y := l.investment.tradeYears[p.ID]; y > 0 && related(o, p) && (past == nil || y > l.investment.tradeYears[past.ID]) {
			past = p
		}
	}
	if past != nil {
		d.kind = offerTrade
		d.offer.Reason = strings.NewReplacer("{years}", strconv.Itoa(l.investment.tradeYears[past.ID]),
			"{job}", lowerFirst(past.Name)).Replace(r.Experience)
		return
	}
	if best != "" {
		name := l.c.JobSearch.CredentialNames[best]
		if name == "" {
			name = lowerFirst(l.c.Credential(best).Name)
		}
		d.kind, d.level = offerField, l.c.Credential(best).Level
		d.offer.Reason = strings.ReplaceAll(r.Credential, "{credential}", name)
	}
}
