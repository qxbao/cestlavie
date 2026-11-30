package content

import (
	"fmt"
	"regexp"
	"strings"
)

// LockedReason says why the Life cannot take the Pursuit at this age and in env ("" when it can): the age
// window first, then the Pursuit's own `locked` text for its `when` condition.
func (p *Pursuit) LockedReason(env Env) string {
	return p.LockedReasonFor(env, p.Available(env))
}

// LockedReasonFor is LockedReason when the caller already knows whether the Pursuit is available.
func (p *Pursuit) LockedReasonFor(env Env, available bool) string {
	switch {
	case env.Age < p.MinAge:
		return fmt.Sprintf("Từ %d tuổi", p.MinAge)
	case env.Age > p.MaxAge:
		return fmt.Sprintf("Chỉ đến %d tuổi", p.MaxAge)
	case available:
		return ""
	case p.Locked != "":
		return p.Locked
	}
	return "Chưa hợp với hoàn cảnh của bạn"
}

var clauseRe = regexp.MustCompile(`^soul\.(\w+)\s*(>=|<=|>|<|==)\s*(-?\d+)$`)

var opText = map[string]string{">=": "≥", "<=": "≤", ">": ">", "<": "<", "==": "="}

// Requirement turns a Realm Pursuit's `when` into a player-facing "Công đức ≥ 70, Nghiệp ≤ 35" when it is
// a plain conjunction of Soul stat comparisons; "" otherwise.
func (c *Cosmology) Requirement(when string) string {
	if when == "" {
		return ""
	}
	var parts []string
	for _, clause := range strings.Split(when, "&&") {
		m := clauseRe.FindStringSubmatch(strings.TrimSpace(clause))
		if m == nil {
			return ""
		}
		parts = append(parts, c.StatName(m[1])+" "+opText[m[2]]+" "+m[3])
	}
	return strings.Join(parts, ", ")
}

// Milestone cards ask "what life do you want?" at moments the engine detects (ui-design §10). The engine
// schedules or queues the card with these ids when it exists in the content; a bundle without them plays on.
const (
	MilestoneJobLost      = "milestone_job_lost" // a Life lost its job (a plan, drawn the next year)
	MilestoneRetired      = "milestone_retired"  // a Life retired (a plan, drawn the next year)
	MilestoneArrivePrefix = "milestone_arrive_"  // + Realm id: the Soul arrives in a Realm
	MilestoneRankPrefix   = "milestone_rank_"    // + Role id + "_" + rank id: the Soul takes a new rank
)

// StatName is the display name of a Cosmology stat or of a stat every Cosmology shares (memory, Veneration);
// its id when unknown, which the loader refuses for a Realm Pursuit's growth.
func (c *Cosmology) StatName(id string) string {
	for _, s := range c.Stats {
		if s.ID == id {
			return s.Name
		}
	}
	if n := c.shared[id]; n != "" {
		return n
	}
	return id
}
