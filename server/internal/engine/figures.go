package engine

import (
	"math/rand/v2"
	"slices"
	"strings"

	"cestlavie/server/content"
)

// Figure is a persistent person of a Life: family, friends, enemies, accomplices, patrons.
type Figure struct {
	ID                  int                `json:"id"`
	Name                string             `json:"name"`
	BirthName           content.PersonName `json:"birth_name"`
	Sex                 string             `json:"sex"`
	Faith               string             `json:"faith"`
	Standing            string             `json:"standing"`
	MarriedSurname      string             `json:"married_surname,omitempty"`
	Role                string             `json:"role"`
	Age                 int                `json:"age"`
	Alive               bool               `json:"alive"`
	Attachment          int                `json:"attachment"`       // how close the Figure is to the Life, 0–100
	Loyalty             int                `json:"loyalty"`          // how far the Figure can be trusted, 0–100
	Money               float64            `json:"money,omitempty"`  // constant international dollars
	Wealth              int                `json:"wealth,omitempty"` // rank in the Territory-year
	InheritedMoney      float64            `json:"inherited_money,omitempty"`
	InheritedBusinesses []BusinessHolding  `json:"inherited_businesses,omitempty"`
	// Blessing and Generation matter for the living world an Afterlife watches: a blessing (+) or haunting (-)
	// the Soul laid on the Figure, and how far a descendant is from the dead Life (0 = not a descendant).
	Blessing   int `json:"blessing,omitempty"`
	Generation int `json:"generation,omitempty"`
	// Apart: the Figure no longer lives with the player (a Life fact says so); their attachment fades yearly.
	Apart bool `json:"apart,omitempty"`
	// Friends and kin (ADR 0013): the year the Life met the Figure and was last in contact, a turning away that
	// stops closeness from growing until a reconciliation, the stage of life in which the friend became the best
	// friend, and whether the Figure was born in a pair.
	Met       int    `json:"met,omitempty"`
	Contact   int    `json:"contact,omitempty"`
	Estranged bool   `json:"estranged,omitempty"`
	BestOf    string `json:"best_of,omitempty"`
	Twin      bool   `json:"twin,omitempty"`
	// IllUntil is the year a Figure in its last illness dies (figures.kin.illness), 0 when not ill.
	IllUntil int `json:"ill_until,omitempty"`
	// Work (ADR 0023, kinwork.go): an Occupation id or a content.Work* state ("" for a small child), the rank held,
	// the years worked, the pay factor of the current job and the last year the work was drawn.
	Work      string  `json:"work,omitempty"`
	WorkRank  int     `json:"work_rank,omitempty"`
	WorkYears int     `json:"work_years,omitempty"`
	PayMult   float64 `json:"pay_mult,omitempty"`
	workYear  int
	// KinLabel is the birth-order name of a sibling ("Anh cả", "Em gái út"), set by Figures() (ADR 0023).
	KinLabel string `json:"kin_label,omitempty"`
	// WorkLabel names the work for the player ("Nhân viên bán hàng", "Nội trợ"), set by Figures() and on prospects.
	WorkLabel     string `json:"work_label,omitempty"`
	paternal      *BirthParent
	lineageParent int // the resident parent's Figure ID for a child born during lineage simulation
}

// Figures returns a copy of the roster (the living and the dead, in the order they appeared).
func (l *Life) Figures() []Figure {
	out := cloneFigures(l.figures)
	apart, abroad := l.apartRoles(), l.terr.ID != l.origin.Territory
	order := l.siblingLabels()
	for i := range out {
		out[i].KinLabel, out[i].WorkLabel = order[i], l.workLabel(out[i])
		switch out[i].Role {
		case content.RoleMother, content.RoleFather, content.RoleSibling, content.RoleChild, content.RoleSpouse, content.RolePartner:
			// Apart follows the household context (home.go), so the caption never keeps a Life at home it has left.
			out[i].Apart = out[i].Alive && !l.underRoof(l.figures[i], apart, abroad)
		default:
			out[i].Apart = out[i].Alive && apart[out[i].Role]
		}
	}
	return out
}

func cloneFigures(figures []Figure) []Figure {
	out := slices.Clone(figures)
	for i := range out {
		out[i].InheritedBusinesses = slices.Clone(out[i].InheritedBusinesses)
	}
	return out
}

// defaults of a Figure met through a Pursuit: attachment, loyalty.
var meetDefaults = map[string][2]int{
	content.RolePartner:    {55, 65},
	content.RoleSpouse:     {60, 70},
	content.RoleFriend:     {40, 60},
	content.RoleEnemy:      {10, 10},
	content.RoleAccomplice: {30, 55},
	content.RolePatron:     {35, 60},
}

// bornInto creates the family a Life is born into: mother, father and up to three siblings.
func (l *Life) bornInto(family BirthFamily) {
	mother := l.newFigure(content.RoleMother, 20+l.rng.IntN(16), 80, 80)
	mother.useBirthParent(family.Mother, l.year)
	f := l.newFigure(content.RoleFather, 22+l.rng.IntN(19), 65, 70)
	f.useBirthParent(family.Father, l.year)
	father := f.BirthName
	if westernMarriage(l.terr.ID, l.birthYear, mix(l.seed, 0, 15)) {
		l.figures[0].takeSurname(father.Surname, l.terr.ID)
	}
	l.identity.BirthName = l.c.DrawName(newRand(mix(l.seed, 0, 11)), l.terr.ID, l.birthYear, l.origin.Sex, l.origin.Faith, l.origin.Standing, father)
	for try := 1; try <= l.c.Life.Figures.Kin.Names.Retries && l.parentNameTaken(l.identity.BirthName.Given); try++ { // never a parent's name
		l.identity.BirthName = l.c.DrawName(newRand(mix(l.seed, 1000+try, kinNameStream)), l.terr.ID, l.birthYear, l.origin.Sex, l.origin.Faith, l.origin.Standing, father)
	}
	l.identity.Name = l.identity.BirthName.Display
	l.identity.Sex = l.origin.Sex
	// An elder sibling was born when the mother was at least 16 and the father at least 18.
	eldest := min(14, l.figures[0].Age-16, l.figures[1].Age-18)
	// Each elder sibling's age is drawn within what the parents' ages allow, so a young mother's children are not
	// all clamped to the same age (2026-12-02 playtest: three siblings of 8 beside a mother of 24).
	// Two elder siblings are never the same age: they are not twins (2026-12-02 playtest: two brothers turned 10 in
	// the same year); an age already taken is drawn again, and a sibling whose age keeps colliding is not born.
	taken := map[int]bool{}
	for n := l.rng.IntN(4); n > 0; n-- {
		age := 1 + l.rng.IntN(max(1, min(14, eldest)))
		for try := 0; try < 3 && taken[age]; try++ {
			age = 1 + l.rng.IntN(max(1, min(14, eldest)))
		}
		if eldest < 1 || taken[age] {
			continue
		}
		taken[age] = true
		l.newFigure(content.RoleSibling, age, 50+l.rng.IntN(20), 60)
	}
	if l.twinBorn(0) { // a twin of the Life, born in the same year
		l.newFigure(content.RoleSibling, 0, 75, 60).Twin = true
	}
}

func (f *Figure) useBirthParent(parent BirthParent, year int) {
	if parent.Name.Surname != "" {
		f.Name, f.BirthName = parent.Name.Display, parent.Name
		if parent.BirthYear != 0 {
			f.Age = max(18, year-parent.BirthYear)
		}
		if parent.Faith != "" {
			f.Faith = parent.Faith
		}
		if parent.Standing != "" {
			f.Standing = parent.Standing
		}
	}
}

func (f Figure) parentAt(year int) BirthParent {
	return BirthParent{Name: f.BirthName, BirthYear: year - f.Age, Faith: f.Faith, Standing: f.Standing}
}

// westernMarriage says whether a wife takes her husband's surname: the Western custom in the UK, the USA and France
// (less often after 1970), the law in Norway from the Names Act of 1923 (a free choice again after 1979), and the law
// in Japan from the Meiji Civil Code of 1898 (one surname per household).
func westernMarriage(territory string, year int, seed uint64) bool {
	// The 1923 Names Act standardized the spouse's surname. The 1979 reform made the choice symmetric.
	if territory == "norway" {
		return year >= 1923 && (year < 1979 || newRand(seed).IntN(4) != 0)
	}
	if territory == "japan" {
		return year >= 1898
	}
	return (territory == "uk" || territory == "usa" || territory == "france") && (year < 1970 || newRand(seed).IntN(4) != 0)
}

// takeSurname gives the Figure a married surname, in the name order of the Territory (family name first in Japan).
func (f *Figure) takeSurname(surname, territory string) {
	f.MarriedSurname, f.Name = surname, f.BirthName.Given+" "+surname
	if territory == "japan" {
		f.Name = surname + " " + f.BirthName.Given
	}
}

func (l *Life) newFigure(role string, age, attachment, loyalty int) *Figure {
	return l.newFigureAs(role, age, attachment, loyalty, "")
}

// newFigureAs is newFigure with the sex fixed ("" = the role's own rule or the Territory–year's birth ratio).
func (l *Life) newFigureAs(role string, age, attachment, loyalty int, fixedSex string) *Figure {
	return l.addBuilt(l.buildFigure(role, age, attachment, loyalty, fixedSex, l.rng.Uint64()))
}

// buildFigure draws a Figure from seed without putting it on the roster (a prospect is shown before it is added):
// sex, background, a name no one in the Life shares and its work (ADR 0023). It changes nothing on the Life.
func (l *Life) buildFigure(role string, age, attachment, loyalty int, fixedSex string, seed uint64) Figure {
	year := l.year - age
	rng := newRand(seed)
	ty := l.terr.At(year)
	sex := drawSex(rng, ty.MaleBirthShare)
	var father BirthParent
	var faith, standing string
	switch role {
	case content.RoleMother:
		sex = "female"
		faith, standing = l.origin.Faith, l.origin.Standing
	case content.RoleFather:
		sex = "male"
		faith, standing = l.origin.Faith, l.origin.Standing
	case content.RoleSpouse:
		sex = "male"
		if l.origin.Sex == "male" {
			sex = "female"
		}
	case content.RoleSibling:
		father = l.figures[1].parentAt(l.year)
		faith, standing = l.origin.Faith, l.origin.Standing
	case content.RoleChild:
		father = BirthParent{Name: l.identity.BirthName, BirthYear: l.birthYear, Faith: l.faith, Standing: l.origin.Standing}
		faith, standing = l.faith, l.origin.Standing
		if l.origin.Sex == "female" {
			for _, f := range l.figures {
				if f.Role == content.RoleSpouse && f.Alive && f.Sex == "male" {
					father = f.parentAt(l.year)
					faith, standing = f.Faith, f.Standing
					break
				}
			}
		}
	}
	if fixedSex != "" {
		sex = fixedSex
	}
	faith, standing = namingBackground(newRand(mix(seed, 0, 16)), ty, faith, standing)
	name := l.c.DrawName(rng, l.terr.ID, year, sex, faith, standing, father.Name)
	if role == content.RoleSibling || role == content.RoleChild { // no newborn shares the name of a sibling or child
		for try := 1; try <= l.c.Life.Figures.Kin.Names.Retries && l.nameTaken(name.Given); try++ {
			name = l.c.DrawName(newRand(mix(seed, try, kinNameStream)), l.terr.ID, year, sex, faith, standing, father.Name)
		}
	}
	// No two people in a Life share a full name (two friends "Vương Kiến Quốc", a wife named like the sister).
	for try := 1; try <= l.c.Life.Figures.Kin.Names.Retries && l.displayTaken(name.Display); try++ {
		name = l.c.DrawName(newRand(mix(seed, 100+try, kinNameStream)), l.terr.ID, year, sex, faith, standing, father.Name)
	}
	f := Figure{
		ID: len(l.figures) + 1, Name: name.Display, BirthName: name, Sex: sex, Faith: faith, Standing: standing,
		Role: role, Age: age, Alive: true, Met: l.year, Contact: l.year,
		Attachment: attachment, Loyalty: loyalty,
	}
	if role == content.RoleChild {
		f.paternal = &father
	}
	l.updateWork(&f, l.kinWorkRand(f.ID))
	return f
}

// addBuilt puts a built Figure on the roster: an heir's starting Money, a spouse's married name and the wedding,
// the cap on friends.
func (l *Life) addBuilt(built Figure) *Figure {
	l.figures = append(l.figures, built)
	l.figDirty = true
	f := &l.figures[len(l.figures)-1]
	if f.isHeir() {
		f.Money, f.Wealth = l.market.wealthAtRank(0.5), 50
	}
	switch f.Role {
	case content.RoleSpouse:
		l.marryNames(f)
		l.weddingWorth = l.money.NetWorth
	case content.RoleFriend:
		id := f.ID
		l.trimFriends(id)
		f = &l.figures[id-1]
	}
	return f
}

func (f Figure) isHeir() bool {
	return f.Alive && (f.Role == content.RoleChild || f.Role == content.RoleSpouse)
}

// transferEstate distributes the remaining net estate at death. The Life's final Money
// and Legacy still describe its position before distribution.
func (l *Life) transferEstate() []Entry {
	var heirs []int
	for i, f := range l.figures {
		if f.isHeir() {
			heirs = append(heirs, i)
		}
	}
	if len(heirs) == 0 {
		return nil
	}
	estate := max(0, l.money.NetWorth)
	will := l.willOption() // without a will the estate is shared equally
	shares, cause := l.estateShares(estate, heirs, will)
	for _, i := range heirs {
		f := &l.figures[i]
		f.InheritedMoney = shares[i]
		f.Money += shares[i]
		for _, business := range l.investment.businesses {
			f.inheritBusiness(business.BusinessHolding, len(heirs))
		}
		f.Wealth = l.market.wealthRank(f.Money)
	}
	l.figDirty = true
	return l.willEntries(will, estate, heirs, shares, cause)
}

// inheritBusiness records the stake already accounted for in the heir's net estate share.
func (f *Figure) inheritBusiness(stake BusinessHolding, heirs int) {
	stake.Value /= float64(heirs)
	stake.LastProfit /= float64(heirs)
	f.InheritedBusinesses = append(f.InheritedBusinesses, stake)
}

// addFigure adds a Figure from an outcome; zero attachment/loyalty take the role's defaults.
func (l *Life) addFigure(role string, attachment, loyalty int) *Figure {
	if role == content.RoleChild { // a child by choice: a newborn of the living spouse
		if !l.canHaveChildByChoice() {
			return nil
		}
		c := l.newChildWith(orDefault(attachment, 70), orDefault(loyalty, 80))
		l.cardBirth = l.cardBirth || c != nil
		return c
	}
	return l.meet(role, attachment, loyalty)
}

// rosterFull reports whether the roster holds figures.max living Figures. The dead stay on the roster (memory,
// Veneration, IDs that are indexes) but no longer take a place, so a long Life can still meet people and have children.
func (l *Life) rosterFull() bool {
	alive := 0
	for _, f := range l.figures {
		if f.Alive && f.Role != content.RoleOldFriend {
			alive++
		}
	}
	return alive >= l.c.Life.Figures.Max
}

// meet adds a new Figure unless the roster is full or the Life already has a living spouse.
func (l *Life) meet(role string, attachment, loyalty int) *Figure {
	if l.rosterFull() {
		return nil
	}
	if role == content.RoleSpouse && l.hasAlive(content.RoleSpouse) {
		return nil
	}
	d := meetDefaults[role]
	if attachment == 0 {
		attachment = d[0]
	}
	if loyalty == 0 {
		loyalty = d[1]
	}
	age := l.Age() + l.rng.IntN(9) - 4
	youngest := 16
	if l.Age() < 16 { // a child's friends are children too
		youngest = 5
	}
	if role == content.RolePatron { // a patron is a grown-up a generation ahead, never a teenager
		age = max(l.Age()+15, 30) + (age - l.Age())
	}
	return l.newFigure(role, max(age, youngest), attachment, loyalty)
}

func (l *Life) hasAlive(role string) bool {
	return slices.ContainsFunc(l.figures, func(f Figure) bool { return f.Alive && f.Role == role })
}

// ageFigures runs a year of the roster: everyone ages, may die, may have children, and
// loyalty drifts. An accomplice whose loyalty has fallen too low may betray the Life, which
// turns them into an enemy and raises Heat.
func (l *Life) ageFigures() (entries []Entry, childBorn bool) {
	cfg := l.c.Life.Figures
	text := func(t, name string) string { return strings.ReplaceAll(t, "{name}", name) }
	m := &l.terr.At(l.year).Mortality
	var out []Entry
	l.fadeApart()
	l.endChildcare()
	apart, focus := l.apartRoles(), ""
	if f := l.activeFocus(l.year); f != nil {
		focus = f.ID
	}
	n := len(l.figures) // Figures added below do not age in the year they appear
	for i := range n {
		f := &l.figures[i]
		if !f.Alive {
			continue
		}
		f.Age++
		dies := l.rng.Float64() < m.Q(f.Age) // drawn every year, ill or not, so the draws after it stay in step
		if f.IllUntil > 0 {
			dies = l.year >= f.IllUntil // a last illness fixes the year of death
		} else if dies {
			if e, ok := l.figureFallsIll(f); ok {
				out = append(out, e)
				dies = false
			}
		}
		if dies {
			f.Alive, l.figDirty = false, true
			line := cfg.Texts.Death
			if as := cfg.Texts.DeathAs[f.Role]; as != "" {
				line = as
			}
			e := Entry{EventID: "figure_death", Text: text(line, f.Name), Kind: KindSystem, Tone: content.ToneHard}
			if h, r := l.grief(*f); h != 0 { // losing someone close hurts, by closeness and years together
				l.apply(content.StatHappiness, h)
				e.Effects = []Effect{{Stat: content.StatHappiness, Delta: h}}
				if r != 0 {
					l.apply(content.StatRelations, r)
					e.Effects = append(e.Effects, Effect{Stat: content.StatRelations, Delta: r})
				}
				l.scheduleRemembrance(*f)
				if id := l.c.Life.Figures.Kin.Grief.Facts[f.Role]; id != "" { // mourning lasts (ADR 0036)
					l.renewFact(id)
				}
			}
			if id := cfg.Kin.DeathCards[f.Role]; id != "" { // the card that follows this death (widowhood)
				l.plans = append(l.plans, plan{event: id, year: l.year + 1, until: l.year + 3})
			}
			out = append(out, e)
			if inherited, ok := l.inheritFrom(*f); ok {
				out = append(out, inherited)
			}
			continue
		}
		drift := l.rng.IntN(7) - 3 + (f.Attachment-50)/25
		if f.Role == content.RoleAccomplice {
			drift -= l.stats.Heat / 25 // accomplices lose nerve when the Life runs hot
		}
		if nl := max(0, min(100, f.Loyalty+drift)); nl != f.Loyalty {
			f.Loyalty, l.figDirty = nl, true // the client roster must see the drift
		}
		l.kinDrift(f, focus, apart)
		l.fadeFriend(f)
		work, rank := f.Work, f.WorkRank
		if line := l.updateWork(f, l.kinWorkRand(f.ID)); line != "" {
			out = append(out, Entry{EventID: "figure_work", Text: line, Kind: KindSystem, Tone: content.TonePlain})
		}
		if f.Work != work || f.WorkRank != rank {
			l.figDirty = true
		}
		if f.Role == content.RoleAccomplice && f.Loyalty < cfg.BetrayBelow && l.rng.Float64() < cfg.BetrayChance &&
			(l.lastBetrayal == 0 || l.year >= l.lastBetrayal+cfg.BetrayCooldown) {
			f.Role, f.Loyalty, f.Attachment, l.figDirty = content.RoleEnemy, 0, f.Attachment/3, true
			l.lastBetrayal = l.year
			heat := (cfg.BetrayHeat*(100-l.stats.Heat) + 99) / 100 // what is already known adds less
			l.apply(content.StatHeat, heat)
			out = append(out, Entry{
				EventID: "figure_betrayal", Text: text(cfg.Texts.Betrayal, f.Name), Kind: KindSystem, Tone: content.ToneHard,
				Effects: []Effect{{Stat: content.StatHeat, Delta: heat}},
			})
		}
	}

	out = append(out, l.bestFriends()...)
	out = append(out, l.remembrances()...)
	if s := l.youngerSibling(); s != nil {
		out = append(out, Entry{EventID: "figure_sibling", Text: text(cfg.Texts.Sibling, s.Name), Kind: KindSystem, Tone: content.ToneGood})
	}
	if l.canHaveChild() && l.rng.Float64() < l.unplannedChildChance() {
		if u := cfg.Unplanned; u != nil { // the player decides on the card (ADR 0037)
			if !slices.ContainsFunc(l.plans, func(p plan) bool { return p.event == u.Event }) {
				l.plans = append(l.plans, plan{event: u.Event, year: l.year, until: l.year + 1})
			}
			return out, false
		}
		if c := l.newChild(); c != nil {
			return append(out, Entry{EventID: "figure_child", Text: text(cfg.Texts.Child, c.Name), Kind: KindSystem, Tone: content.ToneGood}), true
		}
	}
	return out, false
}

// youngerSibling lets the mother have another child while the Life is 1 to 12: a yearly chance from the Life's own
// stream (figures.younger_sibling_chance), none past mother_max_age, without the father or with the roster full.
func (l *Life) youngerSibling() *Figure {
	cfg := l.c.Life.Figures
	age := l.Age()
	if age < 1 || age > 12 || len(l.figures) < 2 || cfg.Texts.Sibling == "" {
		return nil
	}
	mother, father := l.figures[0], l.figures[1]
	if !mother.Alive || !father.Alive || mother.Age > cfg.MotherMaxAge || len(l.figures) >= cfg.Max {
		return nil
	}
	chance := cfg.YoungerSibling
	if cfg.ContraceptionFrom > 0 && l.year >= cfg.ContraceptionFrom {
		chance = cfg.YoungerSiblingModern
	}
	if rand.New(rand.NewPCG(mix(l.seed, l.year, youngerSiblingStream), 0)).Float64() >= chance {
		return nil
	}
	return l.newFigure(content.RoleSibling, 0, 60, 60)
}

// figureFallsIll turns the death the yearly draw gave a Figure into a last illness, for the share of deaths at its
// age that come after one (figures.kin.illness). The draws come from the Figure's own stream, two a year.
func (l *Life) figureFallsIll(f *Figure) (Entry, bool) {
	il := l.c.Life.Figures.Kin.Illness
	if il == nil {
		return Entry{}, false
	}
	r := rand.New(rand.NewPCG(mix(l.seed, f.ID, figureIllStream), uint64(l.year)))
	share, years := r.Float64(), il.Years[r.IntN(len(il.Years))]
	if share >= il.ShareAt(f.Age) {
		return Entry{}, false
	}
	f.IllUntil, l.figDirty = l.year+years, true
	line := il.Onset
	if as := il.OnsetAs[f.Role]; as != "" {
		line = as
	}
	return Entry{EventID: "figure_ill", Text: strings.ReplaceAll(line, "{name}", f.Name), Kind: KindSystem, Tone: content.ToneHard}, true
}

func orDefault(v, d int) int {
	if v == 0 {
		return d
	}
	return v
}

// unplannedChildChance is the yearly chance of a child nobody chose: by the Territory and year where
// figures.unplanned has rows (ADR 0037, lower once the couple chose no children), otherwise small before
// contraception, smaller after, and none once the Life has chosen to live without children.
func (l *Life) unplannedChildChance() float64 {
	cfg := l.c.Life.Figures
	_, free := l.facts[cfg.ChildfreeFact]
	free = free && cfg.ChildfreeFact != ""
	if u := cfg.Unplanned; u != nil {
		if chance, ok := u.ChanceIn(l.terr.ID, l.year); ok {
			if free {
				chance *= u.ChildfreeMult
			}
			return chance
		}
	}
	if free {
		return 0
	}
	if cfg.ContraceptionFrom > 0 && l.year >= cfg.ContraceptionFrom {
		return cfg.ChildChanceModern
	}
	return cfg.ChildChance
}

// coParent reports whether f can be the other parent of the Life's child: the spouse, or a partner the Life lives
// with (the cohabiting fact).
func (l *Life) coParent(f Figure) bool {
	return f.Alive && (f.Role == content.RoleSpouse || f.Role == content.RolePartner && l.facts[content.FactCohabiting] != "")
}

// canHaveChildByChoice: a living spouse or cohabiting partner, an adult Life of child-bearing age and room for
// another child.
func (l *Life) canHaveChildByChoice() bool {
	if l.Age() < 16 || l.Age() > 55 || l.rosterFull() || !slices.ContainsFunc(l.figures, l.coParent) {
		return false
	}
	return l.children() < l.c.Life.Figures.MaxChildren
}

func (l *Life) children() int {
	n := 0
	for _, f := range l.figures {
		if f.Role == content.RoleChild {
			n++
		}
	}
	return n
}

// canHaveChild: a living spouse or cohabiting partner of child-bearing age, an adult Life and room for another child.
func (l *Life) canHaveChild() bool {
	if l.Age() < 18 || l.Age() > 55 || l.rosterFull() {
		return false
	}
	children := 0
	for _, f := range l.figures {
		if f.Role == content.RoleChild {
			children++
		}
	}
	if children >= l.c.Life.Figures.MaxChildren {
		return false
	}
	return slices.ContainsFunc(l.figures, func(f Figure) bool {
		return l.coParent(f) && f.Age >= 18 && f.Age <= 42
	})
}

// newChild adds a newborn child; at the content's twin rate a second child is born with the first.
func (l *Life) newChild() *Figure { return l.newChildWith(70, 80) }

func (l *Life) newChildWith(attachment, loyalty int) *Figure {
	first := l.newFigure(content.RoleChild, 0, attachment, loyalty).ID
	if l.twinBorn(1) && !l.rosterFull() && l.children() < l.c.Life.Figures.MaxChildren {
		second := l.newFigure(content.RoleChild, 0, attachment, loyalty)
		second.Twin, l.figures[first-1].Twin = true, true
	}
	return &l.figures[first-1]
}

// endChildcare clears the `childcare` arrangement once no living child is young enough to need it (2026-12-02
// playtest: "Ông bà trông cháu" still showed with the child 36).
func (l *Life) endChildcare() {
	if _, ok := l.facts[factChildcare]; !ok {
		return
	}
	if slices.ContainsFunc(l.figures, func(f Figure) bool {
		return f.Alive && f.Role == content.RoleChild && f.Age < childcareAge
	}) {
		return
	}
	l.setFacts(&content.FactHook{Clear: []string{factChildcare}})
}

const (
	factChildcare = "childcare"
	childcareAge  = 13 // a child this old goes to school and home alone
)
