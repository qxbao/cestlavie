package balance

import (
	"math/rand/v2"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// Offices (ADR 0017): how far Lives on the civil and military paths climb the Office ladders. A sampled Life follows
// its Pursuit, takes the proof Occupation, answers cards at random and, once a bid row is affordable, bids every year
// it can. Print-only, like the probes: nothing asserts on it (the targets are ADR 0017, Consequences).

// OfficePath is one sampled path: its Pursuit and the Occupation whose top rank opens the ladder.
type OfficePath struct {
	Pursuit, Occupation string
}

// OfficeReach counts, for one path, the Lives that topped the Occupation, held any Office, and the highest rung
// they reached (Rungs[k] = Lives whose highest Office was rung k+1, any track); Top is the Lives that held the
// highest rung of a track, Coup those that held it by a Coup.
type OfficeReach struct {
	Path            OfficePath
	Lives, TopRank  int
	Held, Top, Coup int
	Rungs           []int
	Bids, Won       int // bids made, and climbs to a new highest rung
}

// OfficeSimulate plays lives Lives per path, born 1850–1975 in random Territories.
func OfficeSimulate(c *content.Bundle, paths []OfficePath, lives int, seed uint64) ([]OfficeReach, error) {
	out := make([]OfficeReach, len(paths))
	for p, path := range paths {
		res := make([]officeLife, lives)
		parallel(lives, func(i int) { res[i] = officeRun(c, path, seed+uint64(i)) })
		r := OfficeReach{Path: path, Lives: lives}
		for _, l := range res {
			if l.err != nil {
				return nil, l.err
			}
			r.Bids += l.bids
			r.Won += l.won
			if l.topRank {
				r.TopRank++
			}
			if l.highest == 0 {
				continue
			}
			r.Held++
			for len(r.Rungs) < l.highest {
				r.Rungs = append(r.Rungs, 0)
			}
			r.Rungs[l.highest-1]++
			if l.top {
				r.Top++
			}
			if l.coup {
				r.Coup++
			}
		}
		out[p] = r
	}
	return out, nil
}

type officeLife struct {
	err                error
	topRank, top, coup bool
	highest, bids, won int
}

func officeRun(c *content.Bundle, path OfficePath, seed uint64) officeLife {
	var out officeLife
	pick := rand.New(rand.NewPCG(seed, 0x510e527fade682d1))
	birth := engine.Birth{Year: c.World.From + pick.IntN(probeLastBirth-c.World.From+1)}
	l, err := engine.Start(c, seed, birth)
	if err != nil {
		out.err = err
		return out
	}
	job := c.Occupation(path.Occupation)
	for l.Status() != engine.Dead {
		if l.Status() == engine.Deciding {
			d := l.Pending()
			ch := content.JobDeclineID
			if d.EventID != content.JobOfferID {
				ch = d.Choices[pick.IntN(len(d.Choices))].ID
			}
			if _, err := l.Choose(ch); err != nil {
				out.err = err
				return out
			}
			continue
		}
		main := c.DefaultPursuit().ID
		for _, p := range l.Pursuits() {
			if p.ID == path.Pursuit && p.Available {
				main = p.ID
			}
		}
		at := l.Year()
		if err := l.SetPursuit(at, main, ""); err != nil && l.Year() == at && l.Status() == engine.Running {
			out.err = err
			return out
		}
		if l.Status() == engine.Dead {
			break
		}
		if job != nil && main == path.Pursuit && at-birth.Year >= 18 {
			if gate := job.Credentials; len(gate) > 0 && !holds(l, gate[0]) {
				// A Credential-gated job (military_officer): serve in the ranks first; the officer course gives the Credential.
				takeProofOccupation(l, "army_service", at)
			} else {
				takeProofOccupation(l, job.ID, at)
			}
		}
		if job != nil && l.Occupation().ID == job.ID && l.Occupation().Rank == job.Ranks[len(job.Ranks)-1].ID {
			out.topRank = true
		}
		if l.Status() != engine.Running {
			continue
		}
		for _, o := range l.Investments().Options {
			if o.Kind == "office" && o.Affordable {
				out.bids++
				if _, err := l.Choose(o.ChoiceID); err == nil {
					break
				}
			}
		}
		if o := l.OfficeHeld(); o != nil {
			if o.Rank > out.highest {
				out.highest = o.Rank
				out.won++
			}
			out.top = out.top || o.Top
			out.coup = out.coup || o.Way == content.WayCoup
		}
	}
	return out
}

// holds reports whether the Life holds the Credential at its highest listed rung.
func holds(l *engine.Life, id string) bool {
	for _, c := range l.Work().Credentials {
		if c.ID == id {
			return true
		}
	}
	return false
}
