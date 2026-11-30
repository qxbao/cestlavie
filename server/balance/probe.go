package balance

import (
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"sync"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// The probes measure how often a few specific cards and mechanics happen in random Lives. They only read: they
// change no content and no engine rule, and nothing asserts on them (print-only, like the ledger report).

// probeLastBirth keeps the births of the random-Life probe early enough for a Life to end before the World does.
const probeLastBirth = 1975

// KinChecks are the years after leaving home at which the closeness of parents and siblings is read.
var KinChecks = []int{0, 5, 10, 20}

// KinRoles are the roles whose Attachment the probe follows after the Life leaves home.
var KinRoles = []string{content.RoleMother, content.RoleFather, content.RoleSibling}

// ProbeLives is what the random-Life probe found (exam give-up, retirement, fade of kin).
type ProbeLives struct {
	Lives, Reached60 int
	// ExamGiveup counts the Lives that met school_exam_giveup; the Exam* fields count, of those, the Lives that
	// already held something else when it came (see examRoutes).
	ExamGiveup, ExamTriedCollege, ExamCivilPass, ExamCredential, ExamJob, ExamAnyOther int
	// Forced and Early count the Lives that met retire_forced_health and retire_early; the ages are those at the card.
	Forced, Early         int
	ForcedAges, EarlyAges []int
	// Kin[role][i] are the Attachment values of the Figures of the role (alive at leaving home and still alive)
	// KinChecks[i] years after leaving home; KinHome[role] counts the Figures alive at leaving home.
	Kin     map[string][][]int
	KinHome map[string]int
	LeaveAt int
}

type lifeProbe struct {
	err     error
	seen    map[string]int // card id -> age at which it was first met
	reached int            // oldest age reached
	exam    [5]bool        // see examRoutes
	kin     map[string][][]int
	kinHome map[string]int
}

// parallel runs fn(i) for i in [0, n) on one goroutine per CPU.
func parallel(n int, fn func(i int)) {
	workers := runtime.NumCPU()
	var wg sync.WaitGroup
	for wk := range workers {
		wg.Go(func() {
			for i := wk; i < n; i += workers {
				fn(i)
			}
		})
	}
	wg.Wait()
}

// playLifeWith plays the Life stage of s with random answers. met is called with the id of every card drawn
// (a decision as it comes up, an automatic card from the year's entries), after is called after every step, and
// the loop ends at death or when stop says so.
func playLifeWith(s *engine.Soul, pick *rand.Rand, met func(string), after func(), stop func() bool) error {
	for s.Stage() == engine.StageLife && !stop() {
		if d := s.Pending(); d != nil {
			met(d.EventID)
			if _, err := s.Choose(d.Choices[pick.IntN(len(d.Choices))].ID); err != nil {
				return err
			}
			after()
			continue
		}
		ys := s.Advance()
		for _, y := range ys {
			for _, e := range y.Entries {
				met(e.EventID)
			}
		}
		after()
		if len(ys) == 0 && s.Pending() == nil {
			break
		}
	}
	return nil
}

// ProbeLifeSimulate plays `lives` random Lives (random birth in any Territory, default Pursuit, random answers).
func ProbeLifeSimulate(c *content.Bundle, lives int, seed uint64) (ProbeLives, error) {
	res := make([]lifeProbe, lives)
	parallel(lives, func(i int) { res[i] = probeLife(c, seed+uint64(i)) })
	out := ProbeLives{Kin: map[string][][]int{}, KinHome: map[string]int{}, LeaveAt: c.Life.Household.LeaveAge}
	for _, role := range KinRoles {
		out.Kin[role] = make([][]int, len(KinChecks))
	}
	for _, r := range res {
		if r.err != nil {
			return ProbeLives{}, r.err
		}
		out.Lives++
		if r.reached >= 60 {
			out.Reached60++
		}
		if _, ok := r.seen["school_exam_giveup"]; ok {
			out.ExamGiveup++
			for i, p := range []*int{&out.ExamTriedCollege, &out.ExamCivilPass, &out.ExamCredential, &out.ExamJob, &out.ExamAnyOther} {
				if r.exam[i] {
					*p++
				}
			}
		}
		if age, ok := r.seen["retire_forced_health"]; ok {
			out.Forced++
			out.ForcedAges = append(out.ForcedAges, age)
		}
		if age, ok := r.seen["retire_early"]; ok {
			out.Early++
			out.EarlyAges = append(out.EarlyAges, age)
		}
		for _, role := range KinRoles {
			out.KinHome[role] += r.kinHome[role]
			for i := range KinChecks {
				if r.kin[role] != nil {
					out.Kin[role][i] = append(out.Kin[role][i], r.kin[role][i]...)
				}
			}
		}
	}
	return out, nil
}

func probeLife(c *content.Bundle, seed uint64) lifeProbe {
	r := lifeProbe{seen: map[string]int{}, kin: map[string][][]int{}, kinHome: map[string]int{}}
	pick := rand.New(rand.NewPCG(seed, 0x3c6ef372fe94f82b))
	year := c.World.From + pick.IntN(probeLastBirth-c.World.From+1)
	s, err := engine.StartSoul(c, seed, engine.Birth{Year: year})
	if err != nil {
		r.err = err
		return r
	}
	leave, next := c.Life.Household.LeaveAge, 0
	home := map[int]bool{} // Figures of the kin roles alive when the Life left home
	met := func(id string) {
		if _, ok := r.seen[id]; id == "" || ok {
			return
		}
		r.seen[id] = s.Life().Age()
		if id == "school_exam_giveup" {
			r.exam = examRoutes(s, r.seen)
		}
	}
	after := func() {
		age := s.Life().Age()
		r.reached = max(r.reached, age)
		for next < len(KinChecks) && age >= leave+KinChecks[next] {
			for _, f := range s.Life().Figures() {
				if !slices.Contains(KinRoles, f.Role) {
					continue
				}
				if next == 0 && f.Alive {
					home[f.ID] = true
					r.kinHome[f.Role]++
				}
				if home[f.ID] && f.Alive {
					if r.kin[f.Role] == nil {
						r.kin[f.Role] = make([][]int, len(KinChecks))
					}
					r.kin[f.Role][next] = append(r.kin[f.Role][next], f.Attachment)
				}
			}
			next++
		}
	}
	r.err = playLifeWith(s, pick, met, after, func() bool { return false })
	return r
}

// examRoutes says what a Life that meets school_exam_giveup already holds. The card's own `when` already
// requires the upper-secondary diploma (facts.edu == upper), no field of study and no dropping out, so those are
// the same for every Life met; the measured routes are: [0] a school_college_* card was drawn before (it sat the
// college exam and the fact `field` was not set, so it failed), [1] the civil-service exam was passed (fact
// civil_pass), [2] it holds a credential outside the schooling ladder (a trade certificate, a licence), [3] it has a job, [4] any of the last three.
func examRoutes(s *engine.Soul, seen map[string]int) [5]bool {
	var out [5]bool
	for id := range seen {
		out[0] = out[0] || strings.HasPrefix(id, "school_college_")
	}
	for _, f := range s.Life().Facts() {
		out[1] = out[1] || f.ID == "civil_pass"
	}
	w := s.Life().Work()
	for _, cr := range w.Credentials {
		out[2] = out[2] || s.Content().Credential(cr.ID).Level == 0 // Level > 0 is the schooling ladder itself (the diploma the card needs)
	}
	out[3] = w.Occupation != ""
	out[4] = out[1] || out[2] || out[3]
	return out
}

// Probe1954 is one cohort of the migration_1954 probe.
type Probe1954 struct {
	Territory, Card string
	// Lives were born; Eligible were at least 12 and still in the birth Territory in 1954 or 1955; Met drew the card.
	Lives, Eligible, Met int
}

// ProbeMigrationSimulate plays `lives` Lives per Territory, born in 1900–1940, up to 1955. cards maps a Territory
// to the id prefix of the 1954 cards that brief draws there (migration_1954 also counts migration_1954_parish).
func ProbeMigrationSimulate(c *content.Bundle, lives int, seed uint64, cards map[string]string) ([]Probe1954, error) {
	var out []Probe1954
	for _, terr := range slices.Sorted(func(yield func(string) bool) {
		for k := range cards {
			if !yield(k) {
				return
			}
		}
	}) {
		type one struct {
			eligible, met bool
			err           error
		}
		res := make([]one, lives)
		parallel(lives, func(i int) {
			sd := seed + uint64(i)
			pick := rand.New(rand.NewPCG(sd, 0x1f83d9abfb41bd6b))
			s, err := engine.StartSoul(c, sd, engine.Birth{Year: 1900 + pick.IntN(41), Territory: terr})
			if err != nil {
				res[i].err = err
				return
			}
			res[i].err = playLifeWith(s, pick,
				func(id string) { res[i].met = res[i].met || strings.HasPrefix(id, cards[terr]) },
				func() {
					l := s.Life()
					if (l.Year() == 1954 || l.Year() == 1955) && l.Age() >= 12 && l.Territory().ID == terr {
						res[i].eligible = true
					}
				},
				func() bool { return s.Life().Year() > 1955 })
		})
		p := Probe1954{Territory: terr, Card: cards[terr], Lives: lives}
		for _, r := range res {
			if r.err != nil {
				return nil, r.err
			}
			if r.eligible {
				p.Eligible++
				if r.met {
					p.Met++
				}
			}
		}
		out = append(out, p)
	}
	return out, nil
}

// ProbeCircle is the reach of one Realm among the Souls judged by one Cosmology.
type ProbeCircle struct {
	Cosmology, Realm string
	Souls            int // Souls played
	Dissolved        int
	Judged           int // judged by the Cosmology
	JudgedIn         int // sent straight into the Realm by Judgment
	Reached          int // Souls whose Afterlife reached the Realm (those judged into it included)
	// ReachedYears are the Afterlife years it took the Souls that got there from another Realm (ascending).
	ReachedYears []int
}

// ProbeCircleSimulate plays `souls` whole cycles (random birth, Life on a rotating Pursuit, Judgment). A Soul judged
// by the Cosmology then seeks the Realm with the same bot as the Afterlife report; any other Soul stops at Judgment.
func ProbeCircleSimulate(c *content.Bundle, souls int, seed uint64, cosmology, realm string) (ProbeCircle, error) {
	open := *c // the End of the Three Worlds would cut late-born Souls short: push it out of reach (see Simulate)
	w := *c.World
	w.To += endlessWorldYears
	open.World = &w
	graph := realmGraph(c)
	res := make([]soulRun, souls)
	parallel(souls, func(i int) {
		sd := seed + uint64(i)
		year := c.World.From + rand.New(rand.NewPCG(sd, 0xbb67ae8584caa73b)).IntN(c.World.LastBirth-c.World.From+1)
		p := c.Pursuits[i%len(c.Pursuits)].ID
		res[i] = playSoul(&open, graph, sd, engine.Birth{Year: year}, p, nil, soulRun{onlyCosmology: cosmology, target: realm})
	})
	out := ProbeCircle{Cosmology: cosmology, Realm: realm, Souls: souls}
	for _, r := range res {
		if r.err != nil {
			return ProbeCircle{}, r.err
		}
		switch {
		case r.dissolved:
			out.Dissolved++
			continue
		case r.cosmology != cosmology:
			continue
		}
		out.Judged++
		if r.judged == realm {
			out.JudgedIn++
		}
		if r.reached {
			out.Reached++
			if r.judged != realm {
				out.ReachedYears = append(out.ReachedYears, r.afterYears)
			}
		}
	}
	slices.Sort(out.ReachedYears)
	return out, nil
}
