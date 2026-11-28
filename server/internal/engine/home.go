package engine

import (
	"strings"

	"cestlavie/server/content"
)

// armyJob is the Occupation that counts as military service.
const armyJob = "army_service"

// setHomeEnv fills the household context of the environment (ADR 0013): who lives with the Life, and what it
// is doing. It is derived from the Figures, their Apart state, the Territory, the Occupation and the schooling
// plans, so it adds no state of its own.
func (l *Life) setHomeEnv(env *content.Env) {
	env.Abroad = l.terr.ID != l.origin.Territory
	env.InService = env.Occupation == armyJob
	env.InSchool = l.inSchool(env.Age)
	env.Home = l.homeAt(env.Abroad)
}

func (l *Life) homeAt(abroad bool) content.Home {
	h := content.Home{Partner: "none"}
	apart := l.apartRoles()
	young := l.atHome()
	for _, f := range l.figures {
		if !f.Alive {
			continue
		}
		away := apart[f.Role]
		switch f.Role {
		case content.RoleSpouse, content.RolePartner:
			state := "spouse"
			if f.Role == content.RolePartner {
				state = "dating"
			}
			if away {
				state = "apart"
			}
			if h.Partner == "none" || state == "spouse" {
				h.Partner = state
			}
			if !away {
				h.With = append(h.With, f.Role)
			}
		case content.RoleMother, content.RoleFather, content.RoleSibling:
			// Parents and siblings share the roof only while the Life is a child of the household.
			// An aged parent moved in (late life, the `parent_care` fact) shares the roof of a grown Life too.
			moved := f.Role != content.RoleSibling && l.facts[parentCareFact] == "together"
			if !away && (young && !abroad || moved) {
				h.With = append(h.With, f.Role)
				if f.Role != content.RoleSibling {
					h.Parents++
				}
			}
		case content.RoleChild:
			if !away && f.Age < l.leaveAge() {
				h.With = append(h.With, f.Role)
				h.ChildrenHere++
			}
		}
	}
	return h
}

// inSchool: a school card is planned (college years, graduation), or the Life took the primary or lower
// stage and is still of that age. Dropping out ends it.
func (l *Life) inSchool(age int) bool {
	if l.facts["dropped_out"] != "" {
		return false
	}
	for _, p := range l.plans {
		if strings.HasPrefix(p.event, "school_") {
			return true
		}
	}
	switch l.facts["edu"] {
	case "primary":
		return age <= 14
	case "lower":
		return age <= 17
	}
	return false
}
