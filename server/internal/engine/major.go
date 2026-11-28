package engine

import "cestlavie/server/content"

// Big events (ADR 0013 decision 9): a year is "major" when it brings the death of a close Figure, a
// diagnosis (the `illness` fact appears), a child, a marriage (or a partner moving in), a divorce or a move
// to another Territory. The mark is derived from the Life's state before and after the year, so it draws
// nothing from the RNG and a replay marks the same years.

// Major kinds, matched by the client's notice text.
const (
	MajorDeath     = "death"
	MajorIllness   = "illness"
	MajorChild     = "child"
	MajorMarriage  = "marriage"
	MajorDivorce   = "divorce"
	MajorMigration = "migration"
)

const illnessFact = "illness"

// majorState is what the marks compare: the close Figures alive, the children, partners and exes known,
// the diagnosis and the Territory.
type majorState struct {
	closeAlive map[int]bool
	children   map[int]bool
	partners   map[int]bool
	exes       map[int]bool
	ill        bool
	territory  string
}

func (l *Life) majorState() majorState {
	s := majorState{
		closeAlive: map[int]bool{}, children: map[int]bool{}, partners: map[int]bool{}, exes: map[int]bool{},
		territory: l.terr.ID,
	}
	_, s.ill = l.facts[illnessFact]
	for _, f := range l.figures {
		switch f.Role {
		case content.RoleChild:
			s.children[f.ID] = true
		case content.RoleEx:
			s.exes[f.ID] = true
		case content.RoleSpouse, content.RolePartner:
			s.partners[f.ID] = true
		}
		switch f.Role {
		case content.RoleChild, content.RoleSpouse, content.RolePartner, content.RoleMother, content.RoleFather, content.RoleSibling:
			if f.Alive {
				s.closeAlive[f.ID] = true
			}
		}
	}
	return s
}

// stepYear simulates one year and marks it major when it changed the Life in one of those ways.
func (l *Life) stepYear() Year {
	before := l.majorState()
	y := l.stepYearRaw()
	after := l.majorState()
	mark := func(kind string) {
		if !y.Major {
			y.Major, y.MajorKind = true, kind
		}
	}
	for id := range before.closeAlive {
		if !after.closeAlive[id] && !after.exes[id] {
			mark(MajorDeath)
		}
	}
	if after.ill && !before.ill {
		mark(MajorIllness)
	}
	for id := range after.children {
		if !before.children[id] {
			mark(MajorChild)
		}
	}
	for id := range after.partners {
		if !before.partners[id] {
			mark(MajorMarriage)
		}
	}
	for id := range after.exes {
		if !before.exes[id] {
			mark(MajorDivorce)
		}
	}
	if after.territory != before.territory {
		mark(MajorMigration)
	}
	return y
}
