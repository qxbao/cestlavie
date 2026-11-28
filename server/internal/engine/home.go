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
	env.InService = env.Occupation == armyJob || l.facts[content.FactInService] != ""
	env.InPrison = l.facts[content.FactInPrison] != ""
	env.InSchool = l.inSchool(env.Age)
	env.Home = l.homeAt(env.Abroad)
}

// confinement names where the Life is held this year (ADR 0015): content.FactInPrison, content.FactInService for
// conscripted service, or "" when it is free. A confined Life draws only the cards and Moments written for its place
// and holds no job board.
func (l *Life) confinement() string {
	switch {
	case l.facts[content.FactInPrison] != "":
		return content.FactInPrison
	case l.facts[content.FactInService] != "":
		return content.FactInService
	}
	return ""
}

func (l *Life) homeAt(abroad bool) content.Home {
	h := content.Home{Partner: "none"}
	apart := l.apartRoles()
	for _, f := range l.figures {
		if !f.Alive {
			continue
		}
		switch f.Role {
		case content.RoleSpouse, content.RolePartner:
			state := "spouse"
			if f.Role == content.RolePartner {
				state = "dating"
			}
			if apart[f.Role] {
				state = "apart"
			}
			if h.Partner == "none" || state == "spouse" {
				h.Partner = state
			}
		}
		if !l.underRoof(f, apart, abroad) {
			continue
		}
		h.With = append(h.With, f.Role)
		switch f.Role {
		case content.RoleMother, content.RoleFather:
			h.Parents++
		case content.RoleChild:
			h.ChildrenHere++
		}
	}
	return h
}

// isHousehold reports whether a role's place in the home follows underRoof (family), not only the Apart facts.
func isHousehold(role string) bool {
	switch role {
	case content.RoleMother, content.RoleFather, content.RoleSibling, content.RoleChild, content.RoleSpouse, content.RolePartner:
		return true
	}
	return false
}

// underRoof reports whether a living family Figure shares the Life's home this year. Parents and siblings share it
// only while the Life is a child of the household (an aged parent who moved in, the `parent_care` fact, shares a
// grown Life's home too); a partner or spouse unless apart; a child until the leave age. Friends never do.
func (l *Life) underRoof(f Figure, apart map[string]bool, abroad bool) bool {
	if !f.Alive || apart[f.Role] {
		return false
	}
	switch f.Role {
	case content.RoleSpouse, content.RolePartner:
		return true
	case content.RoleMother, content.RoleFather, content.RoleSibling:
		moved := f.Role != content.RoleSibling && l.facts[parentCareFact] == "together"
		return l.atHome() && !abroad || moved
	case content.RoleChild:
		return f.Age < l.leaveAge()
	}
	return false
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
