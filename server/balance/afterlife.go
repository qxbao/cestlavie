package balance

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// AfterlifeConfig selects what AfterlifeSimulate plays. Soul i is a whole cycle from birth: a Life on a
// forced Pursuit (rotated over Pursuits), Judgment, then an Afterlife played by a bot. Even-numbered Souls
// take the natural journey (to measure how long and how full an Afterlife is); odd-numbered Souls seek a
// target Realm (to check that every Realm can be reached).
type AfterlifeConfig struct {
	Souls    int
	Seed     uint64 // Soul i uses seed Seed+i
	Workers  int    // 0 = one per CPU
	Pursuits []string
	Cohort   BirthCohort
	// Dark and Bright name the Pursuits whose Role holders are compared after death.
	Dark, Bright []string
	// Prefer makes the bot answer a card with a fixed choice (event id to choice id) when it comes up in a Life.
	// A cohort uses it to put Souls into a Faith that no random answer reaches often enough (a Conversion).
	Prefer map[string]string
}

// Standing holds the sample sizes and mean ladder shares reached by dark and
// bright Role holders during natural Afterlife journeys in one Cosmology.
type Standing struct {
	DarkN, BrightN int
	Dark, Bright   float64
}

// Ratio is how the dark Souls fare against the bright ones (1 = equal, above 1 = better). It is 0 when either
// group is empty.
func (s *Standing) Ratio() float64 {
	if s.DarkN == 0 || s.BrightN == 0 || s.Bright == 0 {
		return 0
	}
	return s.Dark / s.Bright
}

// MaxAfterlifeYears caps every simulated Afterlife; a journey that reaches it counts at the cap.
const MaxAfterlifeYears = 150

// journeyRealms is how many Realms a Soul without a Role visits before its natural journey ends.
const journeyRealms = 5

// Ladder counts the Souls of one Role: how many took it up and how many climbed to the top rank.
type Ladder struct {
	Entered, Top int
	// TopYears are the Afterlife years it took the Souls that reached the top (ascending).
	TopYears []int
}

// Target counts the attempts to reach one Realm and the Souls that got there.
type Target struct{ Tried, Reached int }

// AfterlifeReport is what AfterlifeSimulate found.
type AfterlifeReport struct {
	Souls     int
	Dissolved int
	// Judged counts the Souls the Judgment sent to each Realm.
	Judged map[string]int
	// Ladders counts the Souls of each Role and those that reached its top rank.
	Ladders map[string]*Ladder
	// Targets counts, for every Realm, the Souls that tried to reach it and those that did.
	Targets map[string]*Target
	// Median length of a Life (years) and decision cards, and of a natural Afterlife journey.
	// AfterCards counts the drawn cards only; the steps of a Role quest line are scripted and counted apart in
	// AfterQuestSteps (median per journey).
	LifeYears, LifeCards, AfterYears, AfterCards, AfterQuestSteps float64
	// Journeys is the number of natural Afterlife journeys measured.
	Journeys int
	// Standings compares Souls whose natural journey included a Role ladder,
	// grouped by their judging Cosmology.
	Standings map[string]*Standing
}

type soulRun struct {
	err                    error
	dissolved              bool
	judged                 string
	role                   string
	roleRanks, topRank     int
	topYear                int // Afterlife year the top rank was reached (0 = never)
	journey                bool
	target                 string
	reached                bool
	lifeYears, lifeCards   int
	afterYears, afterCards int
	questSteps             int // quest-line steps met (not counted in afterCards)
	finishedJourney        bool
	cosmology              string  // the Cosmology that judged the Soul
	group                  string  // "dark" or "bright" for the proof paths, "" for the other Pursuits
	standing               float64 // the share of the Role's ladder climbed (natural journeys only)
	seekIdx                int     // which Realm of its Cosmology a seeking Soul aims for (see playSoul)
	onlyCosmology          string  // probe: stop at Judgment unless this Cosmology judged the Soul (target is then preset)
}

// AfterlifeSimulate plays Cfg.Souls whole cycles and summarises them.
func AfterlifeSimulate(c *content.Bundle, cfg AfterlifeConfig) (AfterlifeReport, error) {
	from, to, err := birthRange(c, cfg.Cohort)
	if err != nil {
		return AfterlifeReport{}, err
	}
	if len(cfg.Pursuits) == 0 { // every Pursuit of the content in turn, so that Lives of every kind are judged
		for _, p := range c.Pursuits {
			cfg.Pursuits = append(cfg.Pursuits, p.ID)
		}
	}
	open := *c // the End of the Three Worlds would cut late-born Souls short: push it out of reach (see Simulate)
	w := *c.World
	w.To += endlessWorldYears
	open.World = &w
	graph := realmGraph(c)

	res := make([]soulRun, cfg.Souls)
	workers := cfg.Workers
	if workers <= 0 {
		workers = runtime.NumCPU()
	}
	var wg sync.WaitGroup
	for wk := range workers {
		wg.Go(func() {
			for i := wk; i < cfg.Souls; i += workers {
				seed := cfg.Seed + uint64(i)
				year := from + int(rand.New(rand.NewPCG(seed, 0xbb67ae8584caa73b)).IntN(to-from+1))
				birth := engine.Birth{Year: year, Territory: cfg.Cohort.Territory}
				run := soulRun{journey: i%2 == 0}
				switch p := cfg.Pursuits[i%len(cfg.Pursuits)]; {
				case slices.Contains(cfg.Dark, p):
					run.group = "dark"
				case slices.Contains(cfg.Bright, p):
					run.group = "bright"
				}
				if !run.journey {
					run.seekIdx = i / 2 // the target Realm is picked once the Judgment has named the Cosmology
				}
				res[i] = playSoul(&open, graph, seed, birth, cfg.Pursuits[i%len(cfg.Pursuits)], cfg.Prefer, run)
			}
		})
	}
	wg.Wait()
	for _, r := range res {
		if r.err != nil {
			return AfterlifeReport{}, r.err
		}
	}
	return summariseAfterlife(c, res), nil
}

func summariseAfterlife(c *content.Bundle, res []soulRun) AfterlifeReport {
	rep := AfterlifeReport{Souls: len(res), Judged: map[string]int{}, Ladders: map[string]*Ladder{}, Targets: map[string]*Target{},
		Standings: map[string]*Standing{}}
	for _, r := range c.Afterlife.Roles {
		rep.Ladders[r.ID] = &Ladder{}
	}
	for _, r := range c.Afterlife.Realms {
		rep.Targets[r.ID] = &Target{}
	}
	var lifeYears, lifeCards, afterYears, afterCards, quest []int
	for _, r := range res {
		if r.dissolved {
			rep.Dissolved++
			continue
		}
		lifeYears, lifeCards = append(lifeYears, r.lifeYears), append(lifeCards, r.lifeCards)
		rep.Judged[r.judged]++
		if l := rep.Ladders[r.role]; l != nil && r.journey { // only the natural journeys climb
			l.Entered++
			if r.topRank > 0 && r.topRank == r.roleRanks {
				l.Top++
				l.TopYears = append(l.TopYears, r.topYear)
			}
		}
		if t := rep.Targets[r.target]; t != nil {
			t.Tried++
			if r.reached {
				t.Reached++
			}
		}
		if r.journey && r.finishedJourney {
			afterYears, afterCards = append(afterYears, r.afterYears), append(afterCards, r.afterCards)
			quest = append(quest, r.questSteps)
		}
		if r.journey && r.group != "" && r.roleRanks > 0 {
			st := rep.Standings[r.cosmology]
			if st == nil {
				st = &Standing{}
				rep.Standings[r.cosmology] = st
			}
			if r.group == "dark" {
				st.Dark, st.DarkN = st.Dark+r.standing, st.DarkN+1
			} else {
				st.Bright, st.BrightN = st.Bright+r.standing, st.BrightN+1
			}
		}
	}
	for _, l := range rep.Ladders {
		sort.Ints(l.TopYears)
	}
	for _, st := range rep.Standings { // sums become means
		if st.DarkN > 0 {
			st.Dark /= float64(st.DarkN)
		}
		if st.BrightN > 0 {
			st.Bright /= float64(st.BrightN)
		}
	}
	rep.LifeYears, rep.LifeCards = median(lifeYears), median(lifeCards)
	rep.AfterYears, rep.AfterCards = median(afterYears), median(afterCards)
	rep.AfterQuestSteps = median(quest)
	rep.Journeys = len(afterYears)
	return rep
}

func median(v []int) float64 {
	if len(v) == 0 {
		return 0
	}
	s := slices.Clone(v)
	slices.Sort(s)
	return float64(s[len(s)/2])
}

// realmGraph lists, for every Realm, the moves (Sentences and Offers) that lead to another Realm (ADR 0022).
func realmGraph(c *content.Bundle) map[string][]content.Move {
	g := map[string][]content.Move{}
	for _, r := range c.Afterlife.Realms {
		g[r.ID] = append(g[r.ID], r.Moves...)
	}
	return g
}

// firstHop returns the move of Realm `from` that starts a shortest path to `to` (nil if there is none).
func firstHop(g map[string][]content.Move, from, to string) *content.Move {
	type node struct {
		realm string
		first *content.Move
	}
	seen := map[string]bool{from: true}
	queue := []node{{realm: from}}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		for i := range g[n.realm] {
			m := &g[n.realm][i]
			if seen[m.To] {
				continue
			}
			seen[m.To] = true
			first := n.first
			if first == nil {
				first = m
			}
			if m.To == to {
				return first
			}
			queue = append(queue, node{m.To, first})
		}
	}
	return nil
}

var clause = regexp.MustCompile(`soul\.(\w+)\s*(>=|<=|>|<)\s*(\d+)`)

// wanted turns a condition into the direction each Cosmology stat must move (+1 up, −1 down).
func wanted(when string) map[string]int {
	out := map[string]int{}
	for _, m := range clause.FindAllStringSubmatch(when, -1) {
		if _, err := strconv.Atoi(m[3]); err != nil {
			continue
		}
		if m[2] == ">=" || m[2] == ">" {
			out[m[1]]++
		} else {
			out[m[1]]--
		}
	}
	return out
}

// seeker picks the Pursuit of a Soul that seeks a target Realm: the Realm Pursuit whose growth moves the stats the
// next hop of the shortest path needs, until its Sentence takes the Soul or its Offer comes (see answer).
func seeker(c *content.Bundle, g map[string][]content.Move, a *engine.Afterlife, target string, pick *rand.Rand) string {
	realm := a.Realm()
	open := map[string]bool{}
	for _, p := range a.Pursuits() {
		open[p.ID] = p.Available
	}
	need := map[string]int{}
	if hop := firstHop(g, realm.ID, target); hop != nil {
		need = wanted(hop.When)
	}
	best, bestScore := []string{realm.DefaultPursuit().ID}, -1<<30
	for _, p := range realm.Pursuits {
		if !open[p.ID] {
			continue
		}
		score := 0
		for s, d := range need {
			score += p.Growth[s] * d
		}
		switch {
		case score > bestScore:
			best, bestScore = []string{p.ID}, score
		case score == bestScore:
			best = append(best, p.ID)
		}
	}
	return best[pick.IntN(len(best))]
}

// climber picks the Realm Pursuit of a Role holder that moves the stats the next promotion asks for.
func climber(c *content.Bundle, g map[string][]content.Move, a *engine.Afterlife, pick *rand.Rand) string {
	realm, r := a.Realm(), a.Role()
	role := c.Afterlife.Role(r.ID)
	if realm.ID != role.Realm { // judged elsewhere (e.g. as a hungry ghost): first go to the Role's own Realm
		return seeker(c, g, a, role.Realm, pick)
	}
	need := wanted(role.Ranks[r.RankNo-1].Promote)
	open := map[string]bool{}
	for _, p := range a.Pursuits() {
		open[p.ID] = p.Available
	}
	best, bestScore := []string{realm.DefaultPursuit().ID}, -1<<30
	for _, p := range realm.Pursuits {
		if !open[p.ID] {
			continue
		}
		score := 0
		for s, d := range need {
			score += p.Growth[s] * d
		}
		switch {
		case score > bestScore:
			best, bestScore = []string{p.ID}, score
		case score == bestScore:
			best = append(best, p.ID)
		}
	}
	return best[pick.IntN(len(best))]
}

// answerOffer answers an Offer card (ADR 0022) for the bot: rebirth and Abiding are always declined (the bot never
// leaves the Afterlife by choice: its length is what is measured); a seeker accepts the Offer that leads along the
// shortest path to its target, a Role holder away from its Realm the way home, and a wanderer answers at random.
func answerOffer(g map[string][]content.Move, a *engine.Afterlife, d *engine.Decision, run soulRun, home string, pick *rand.Rand) string {
	key := strings.TrimPrefix(d.EventID, "offer:")
	_, to, _ := strings.Cut(key, ":")
	switch {
	case key == "rebirth" || key == "abide":
		return engine.OfferDecline
	case run.target != "":
		if hop := firstHop(g, a.Realm().ID, run.target); hop != nil && hop.To == to {
			return engine.OfferAccept
		}
		return engine.OfferDecline
	case home != "":
		if key == "return" || to == home {
			return engine.OfferAccept
		}
		return engine.OfferDecline
	}
	return d.Choices[pick.IntN(len(d.Choices))].ID
}

func playSoul(c *content.Bundle, g map[string][]content.Move, seed uint64, birth engine.Birth, lifePursuit string, prefer map[string]string, run soulRun) soulRun {
	pick := rand.New(rand.NewPCG(seed, 0x6a09e667f3bcc909))
	s, err := engine.StartSoul(c, seed, birth)
	if err != nil {
		run.err = err
		return run
	}
	def := c.DefaultPursuit().ID
	for s.Stage() == engine.StageLife {
		if d := s.Pending(); d != nil {
			run.lifeCards++
			ch := d.Choices[pick.IntN(len(d.Choices))].ID
			if want, ok := prefer[d.EventID]; ok && slices.ContainsFunc(d.Choices, func(o engine.ChoiceOption) bool { return o.ID == want }) {
				ch = want
			}
			if _, err := s.Choose(ch); err != nil {
				run.err = err
				return run
			}
			continue
		}
		main := def
		for _, p := range s.Life().Pursuits() {
			if p.ID == lifePursuit && p.Available {
				main = lifePursuit
			}
		}
		at, stage := s.Life().Year(), s.Stage()
		// An error after the year ran (the Pursuit closed with the new year) is harmless.
		if err := s.SetPursuit(at, main, ""); err != nil && s.Life().Year() == at && s.Stage() == stage {
			run.err = err
			return run
		}
	}
	run.lifeYears = s.Life().Age()
	if s.Stage() != engine.StageJudgment {
		run.err = fmt.Errorf("seed %d: a dead Life must be judged, stage %s", seed, s.Stage())
		return run
	}
	v := s.Verdict()
	if v.Dissolution {
		run.dissolved = true
		return run
	}
	run.judged, run.role, run.cosmology = v.Realm, v.Role, v.Cosmology
	if run.onlyCosmology != "" && v.Cosmology != run.onlyCosmology {
		return run
	}
	if run.onlyCosmology == "" && !run.journey { // a seeker aims for a Realm of the Cosmology that judged it, so reachability is per Cosmology
		var own []string
		for _, r := range c.Afterlife.Realms {
			if r.Cosmology == v.Cosmology {
				own = append(own, r.ID)
			}
		}
		if len(own) > 0 {
			run.target = own[run.seekIdx%len(own)]
		}
	}
	if _, err := s.Choose(engine.ChoiceContinue); err != nil {
		run.err = err
		return run
	}
	return playAfterlife(c, g, s, pick, run)
}

func playAfterlife(c *content.Bundle, g map[string][]content.Move, s *engine.Soul, pick *rand.Rand, run soulRun) soulRun {
	visited := map[string]bool{}
	for s.Stage() == engine.StageAfterlife {
		a := s.Afterlife()
		visited[a.Realm().ID] = true
		if r := a.Role(); r != nil {
			run.roleRanks = r.Ranks
			if r.RankNo > run.topRank {
				run.topRank = r.RankNo
				if r.Reigning {
					run.topYear = a.Year()
				}
			}
		}
		done := false
		switch {
		case run.target != "":
			run.reached = visited[run.target]
			done = run.reached
		case run.journey: // the journey ends when the ladder is climbed or a Soul without a Role has seen enough Realms
			ladder := run.roleRanks > 0 && run.topRank == run.roleRanks
			done = ladder || run.roleRanks == 0 && len(visited) >= journeyRealms
			run.finishedJourney = done
		}
		if a.Year() >= MaxAfterlifeYears {
			run.finishedJourney = run.journey
			done = true
		}
		if done {
			break
		}
		if d := s.Pending(); d != nil {
			if d.Scene == engine.SceneQuest {
				run.questSteps++
			} else {
				run.afterCards++
			}
			ch := d.Choices[pick.IntN(len(d.Choices))].ID
			if strings.HasPrefix(d.EventID, "offer:") {
				home := ""
				if r := a.Role(); r != nil && run.target == "" {
					home = c.Afterlife.Role(r.ID).Realm
				}
				ch = answerOffer(g, a, d, run, home, pick)
			}
			if _, err := s.Choose(ch); err != nil {
				run.err = err
				return run
			}
			continue
		}
		var main string
		if run.target != "" {
			main = seeker(c, g, a, run.target, pick)
		} else if run.roleRanks > 0 {
			main = climber(c, g, a, pick) // a Role holder stays and climbs
		} else { // wanders: any open Pursuit of the Realm
			var open []string
			for _, p := range a.Pursuits() {
				if def := a.Realm().Pursuit(p.ID); p.Available && def != nil {
					open = append(open, p.ID)
				}
			}
			main = open[pick.IntN(len(open))]
		}
		at, stage := a.Year()+1, s.Stage()
		if err := s.SetPursuit(at, main, ""); err != nil && s.Stage() == stage && s.Afterlife().Year() < at {
			run.err = err
			return run
		}
	}
	if run.roleRanks > 0 {
		run.standing = float64(run.topRank) / float64(run.roleRanks)
	}
	if a := s.Afterlife(); a != nil {
		run.afterYears = a.Year()
		visited[a.Realm().ID] = true
		run.reached = run.reached || run.target != "" && visited[run.target]
	}
	// A forced Gate (a second death, or the rebirth Offers declined too often) is a real end of the Afterlife: count
	// the journey, or the length median would only see the long, bot-ended ones.
	if g := s.Gate(); g != nil && g.Forced && run.journey {
		run.finishedJourney = true
	}
	return run
}
