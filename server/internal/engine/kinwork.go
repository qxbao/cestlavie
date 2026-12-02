package engine

import (
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"cestlavie/server/content"
)

// The work of the people around a Life, the shared purse of a marriage, the cap on friends, prospects and birth
// order (ADR 0023). Every rate is content (life.yml `figures.work`, `figures.kin.friends`). The work draws come
// from each Figure's own stream, so they never move the Life's main RNG.

const (
	kinWorkStream  = 23 // mix salt of a Figure's yearly work draws
	prospectStream = 24 // mix salt of the person a dating, matchmaking or marriage choice would bring
)

var sectorIDs = [3]string{"agriculture", "industry", "services"}

// kinWorkRand is the Figure's work stream for the year (a prospect not yet on the roster uses the ID it would take).
func (l *Life) kinWorkRand(id int) *rand.Rand {
	return rand.New(rand.NewPCG(mix(l.seed, id, kinWorkStream), uint64(l.year)))
}

// figurePension is a retired Figure's pension in medians (ADR 0034). A Figure keeps no record of its insured years,
// so it is a typical career: 25 years at the median pay, of which only part was insured where the system covers
// formal work alone (figureInsuredShare); the social pension is the floor once of age.
func figurePension(r content.RetirementRule, age int) float64 {
	full, _ := r.Years()
	p := r.Pension * min(1, 25/float64(full))
	if r.Covers != content.CoversAll {
		p *= figureInsuredShare
	}
	if r.Social > 0 && age >= r.SocialAge {
		p = max(p, r.Social)
	}
	return p
}

// figureInsuredShare is the share of a Figure's pension kept where only formal work pays in.
const figureInsuredShare = 0.6

// figureRetireAge is the age the Figure retires at: the Polity's rule for its sex, else figures.work.retire_age.
func (l *Life) figureRetireAge(f *Figure) (age int, pension float64) {
	polity := l.terr.PolityAt(l.year).ID
	for _, r := range l.c.Retirement {
		if r.Polity == polity && l.year >= r.From && l.year <= r.To {
			if r.FemaleAge > 0 && f.Sex == "female" {
				return r.FemaleAge, figurePension(r, f.Age)
			}
			return r.Age, figurePension(r, f.Age)
		}
	}
	return l.c.Life.Figures.Work.RetireAge, 0
}

// updateWork runs the Figure's work for the year, once a year: school, the first job, a step up, a new job, a lost
// one, retirement. It returns the line about the spouse's change of work ("" when nothing is told).
func (l *Life) updateWork(f *Figure, r *rand.Rand) string {
	w := l.c.Life.Figures.Work
	if w == nil || !f.Alive || f.workYear == l.year {
		return ""
	}
	f.workYear = l.year
	roll := [3]float64{r.Float64(), r.Float64(), r.Float64()} // a fixed number of draws a year
	retireAt, _ := l.figureRetireAge(f)
	was, wasLabel := f.Work, l.workLabel(*f)
	switch {
	case f.Age < w.SchoolAge:
		f.Work = ""
	case f.Age < w.WorkAge:
		f.Work = content.WorkStudent
	case f.Work == content.WorkRetired:
	case f.Age >= retireAt:
		if f.Work != content.WorkHomemaker {
			f.Work, f.WorkRank = content.WorkRetired, 0
		}
	case f.Work == "" || f.Work == content.WorkStudent && f.Age > w.StudyUntil:
		first := f.Work == ""
		if f.Age <= w.StudyUntil && roll[0] < content.ShareAt(w.Study, l.year, f.Sex) {
			f.Work = content.WorkStudent
			break
		}
		if roll[1] < content.ShareAt(w.Homemaker, l.year, f.Sex) {
			f.Work = content.WorkHomemaker
			break
		}
		if first { // an adult met in mid-career has worked since work age
			f.WorkYears = max(0, f.Age-w.WorkAge-r.IntN(4))
		}
		l.drawJob(f, r)
	case f.Work == content.WorkStudent, f.Work == content.WorkHomemaker:
	case f.Work == content.WorkUnemployed:
		if roll[0] < w.FindChance {
			l.drawJob(f, r)
		}
	default:
		f.WorkYears++
		switch {
		case roll[0] < w.LoseChance:
			f.Work, f.WorkRank = content.WorkUnemployed, 0
		case roll[1] < w.ChangeChance:
			l.drawJob(f, r)
		default:
			l.setRank(f)
		}
	}
	if f.Role != content.RoleSpouse || was == "" || f.Work == was {
		return ""
	}
	name := func(t string) string {
		return strings.ReplaceAll(strings.ReplaceAll(t, "{name}", f.Name), "{job}", strings.ToLower(l.workLabel(*f)))
	}
	switch f.Work {
	case content.WorkUnemployed:
		return name(w.Texts.SpouseLostJob)
	case content.WorkRetired:
		return name(w.Texts.SpouseRetired)
	case content.WorkHomemaker, content.WorkStudent:
		return ""
	}
	if l.workLabel(*f) == wasLabel { // a change to a post of the same name is no news (2026-12-02 playtest)
		return ""
	}
	return name(w.Texts.SpouseNewJob)
}

// drawJob gives the Figure an Occupation: with figures.work.dark_share one of the dark or grey Occupations open to it,
// otherwise a sector by the Territory-year employment shares, then one of its bright Occupations open to the Figure
// (one asking for a Credential weighs less). None open: out of work. Three draws whatever is open.
func (l *Life) drawJob(f *Figure, r *rand.Rand) {
	w := l.c.Life.Figures.Work
	env := content.Env{Year: l.year, Age: f.Age, Sex: f.Sex, Territory: l.terr.ID, Polity: l.terr.PolityAt(l.year).ID,
		Standing: f.Standing, Residence: l.residenceKind}
	var pool [4][]*content.Occupation // the three sectors, then the dark and grey Occupations
	var weights [4][]float64
	var sums [4]float64
	for _, o := range l.c.Occupations {
		if slices.Contains(w.Exclude, o.ID) || !o.OpenTo(env) {
			continue
		}
		i := 3
		if o.Kind == "bright" {
			i = slices.Index(sectorIDs[:], o.Sector)
		}
		wt := 1.0
		if len(o.Credentials) > 0 {
			wt = w.CredentialWeight
		}
		pool[i], weights[i], sums[i] = append(pool[i], o), append(weights[i], wt), sums[i]+wt
	}
	s := l.terr.At(l.year).Sectors
	shares := [3]float64{s.Agriculture, s.Industry, s.Services}
	total := 0.0
	for i := range shares {
		if sums[i] == 0 {
			shares[i] = 0
		}
		total += shares[i]
	}
	pickS, pickO, pickD := r.Float64()*total, r.Float64(), r.Float64()
	f.Work, f.WorkRank = content.WorkUnemployed, 0
	sector := 3
	if pickD >= w.DarkShare || sums[3] == 0 {
		if total == 0 {
			return
		}
		sector = 0
		for sector < 2 && (shares[sector] == 0 || pickS >= shares[sector]) {
			pickS -= shares[sector]
			sector++
		}
	}
	pickO *= sums[sector]
	o := len(pool[sector]) - 1
	for i, wt := range weights[sector] {
		if pickO < wt {
			o = i
			break
		}
		pickO -= wt
	}
	f.Work = pool[sector][o].ID
	f.PayMult = 1 + (2*r.Float64()-1)*w.PaySpread
	if f.Role == content.RoleFather && l.parentWork != "" { // after the draws, so the stream stays the same
		if job := l.c.Occupation(l.parentWork); job != nil && job.OpenTo(env) {
			f.Work = job.ID
		}
		l.parentWork = ""
	}
	l.setRank(f)
}

// setRank sets the rank the Figure's years of work reach (rank_years × each rank's min_years), short of a rank that
// asks for a Credential the Occupation itself does not.
func (l *Life) setRank(f *Figure) {
	o := l.c.Occupation(f.Work)
	if o == nil {
		return
	}
	need, rank := 0.0, 0
	for i := 1; i < len(o.Ranks); i++ {
		if !credentialsIn(o.Ranks[i].Credentials, o.Credentials) {
			break
		}
		need += float64(o.Ranks[i].MinYears) * l.c.Life.Figures.Work.RankYears
		if float64(f.WorkYears) < need {
			break
		}
		rank = i
	}
	f.WorkRank = rank
}

func credentialsIn(ids, held []string) bool {
	for _, id := range ids {
		if !slices.Contains(held, id) {
			return false
		}
	}
	return true
}

// workLabel names the Figure's work for the roster and prospects: the rank of its Occupation, or the state.
func (l *Life) workLabel(f Figure) string {
	w := l.c.Life.Figures.Work
	if w == nil || f.Work == "" {
		return ""
	}
	if o := l.c.Occupation(f.Work); o != nil {
		return o.Ranks[min(f.WorkRank, len(o.Ranks)-1)].Name
	}
	return w.Labels[f.Work]
}

// spousePay is the yearly pay of the living spouse: the rank's income × the spouse's pay factor, or the Polity's
// pension once retired (ADR 0023). Zero without a spouse or work.
func (l *Life) spousePay() float64 {
	i := l.firstAlive(content.RoleSpouse)
	if i < 0 || l.c.Life.Figures.Work == nil {
		return 0
	}
	f := &l.figures[i]
	if o := l.c.Occupation(f.Work); o != nil {
		return l.market.medianIncome * o.Ranks[min(f.WorkRank, len(o.Ranks)-1)].Income * f.PayMult
	}
	if f.Work == content.WorkRetired {
		_, pension := l.figureRetireAge(f)
		return l.market.medianIncome * pension
	}
	return 0
}

// divorce pays the ex the share of what the net worth grew by since the wedding; cash first, the rest falls due as
// a debt (changeMoney). Nothing while the Life lives in its parents' household or the net worth did not grow.
func (l *Life) divorce(f *Figure, e *Entry) {
	w := l.c.Life.Figures.Work
	if w == nil || e == nil || l.atHome() {
		return
	}
	gain := l.money.NetWorth - l.weddingWorth
	if gain <= 0 || w.DivorceShare <= 0 {
		return
	}
	pay := gain * w.DivorceShare
	l.changeMoney(-pay)
	e.MoneyChange -= pay
	e.Text = strings.TrimSpace(e.Text + " " + strings.ReplaceAll(w.Texts.Divorce, "{name}", f.Name))
}

// ── friends ──

// trimFriends turns the friend with the lowest attachment (never the best friend nor keep) into an old friend while
// the Life has more than figures.kin.friends.max friends.
func (l *Life) trimFriends(keep int) {
	limit := l.c.Life.Figures.Kin.Friends.Max
	if limit <= 0 {
		return
	}
	for {
		n, pick := 0, -1
		for i, f := range l.figures {
			if !f.Alive || f.Role != content.RoleFriend {
				continue
			}
			n++
			if f.ID != keep && f.BestOf == "" && (pick < 0 || f.Attachment < l.figures[pick].Attachment) {
				pick = i
			}
		}
		if n <= limit || pick < 0 {
			return
		}
		l.figures[pick].Role, l.figDirty = content.RoleOldFriend, true
	}
}

// fadeFriend turns a friend left at the floor of attachment without contact for fade_after years into an old friend.
func (l *Life) fadeFriend(f *Figure) {
	k := &l.c.Life.Figures.Kin
	if f.Role == content.RoleFriend && k.Friends.FadeAfter > 0 && f.BestOf == "" && f.Attachment <= k.Floor &&
		l.year-f.Contact >= k.Friends.FadeAfter {
		f.Role, l.figDirty = content.RoleOldFriend, true
	}
}

// ── prospects ──

// prospect is the person a choice that adds a partner or spouse would bring: drawn from a stream keyed by the year,
// the card and the choice, so the person shown before the choice is the one the outcome adds.
func (l *Life) prospect(role, eventID, choiceID string) Figure {
	h := fnv.New64a()
	h.Write([]byte(eventID + "/" + choiceID))
	r := newRand(mix(l.seed^h.Sum64(), l.year, prospectStream))
	age := max(l.Age()+r.IntN(9)-4, 16)
	d := meetDefaults[role]
	return l.buildFigure(role, age, d[0], d[1], l.partnerSex(), r.Uint64())
}

// prospectOf is the person the choice would bring together with the Life, if it can: a new partner or spouse, the
// partner a wedding would marry, or the friend who would become the partner. Nil for any other choice.
func (l *Life) prospectOf(eventID string, c *content.Choice) *Figure {
	var add string
	var promote, friend bool
	for _, o := range c.Outcomes {
		if p := o.Partner; p != nil {
			add, promote, friend = cmp(add, p.Add), promote || p.Promote, friend || p.Friend
		}
	}
	var f Figure
	switch {
	case add != "" && l.canAddPartner(add):
		f = l.prospect(add, eventID, c.ID)
	case promote && !l.hasAlive(content.RoleSpouse) && l.firstAlive(content.RolePartner) >= 0:
		f = l.figures[l.firstAlive(content.RolePartner)]
	case friend && !l.hasAlive(content.RolePartner) && !l.hasAlive(content.RoleSpouse) && l.friendPartnerPick() >= 0:
		f = l.figures[l.friendPartnerPick()]
	default:
		return nil
	}
	f.WorkLabel = l.workLabel(f)
	return &f
}

func cmp(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// ── birth order ──

var birthOrdinals = []string{"cả", "hai", "ba", "tư", "năm", "sáu", "bảy", "tám", "chín", "mười"}

// siblingLabels names the brothers and sisters by birth order, Northern style (ADR 0023): the children of the
// household are counted from the eldest, the Life included; an elder one is "Anh cả", "Chị hai"…, a younger one
// "Em trai thứ ba", "Em gái thứ tư"…, and the last-born of three or more "Em trai út". By roster index.
func (l *Life) siblingLabels() map[int]string {
	type child struct {
		idx  int // roster index, -1 for the Life
		born int
		sex  string
	}
	kids := []child{{idx: -1, born: l.birthYear, sex: l.origin.Sex}}
	for i, f := range l.figures {
		if f.Role == content.RoleSibling {
			kids = append(kids, child{idx: i, born: l.year - f.Age, sex: f.Sex})
		}
	}
	if len(kids) == 1 {
		return nil
	}
	// The elder first; at the same birth year the roster order (an elder sibling was on it before the Life's twin).
	slices.SortStableFunc(kids, func(a, b child) int {
		if a.born != b.born {
			return a.born - b.born
		}
		ai, bi := a.idx, b.idx
		if ai < 0 {
			ai = 0
		}
		if bi < 0 {
			bi = 0
		}
		return ai - bi
	})
	self := slices.IndexFunc(kids, func(c child) bool { return c.idx < 0 })
	out := map[int]string{}
	for n, c := range kids {
		if c.idx < 0 {
			continue
		}
		ord := strconv.Itoa(n + 1)
		if n < len(birthOrdinals) {
			ord = birthOrdinals[n]
		}
		if n > self {
			ord = "thứ " + ord
			if n == len(kids)-1 && len(kids) >= 3 {
				ord = "út"
			}
			if c.sex == "female" {
				out[c.idx] = "Em gái " + ord
			} else {
				out[c.idx] = "Em trai " + ord
			}
			continue
		}
		if c.sex == "female" {
			out[c.idx] = "Chị " + ord
		} else {
			out[c.idx] = "Anh " + ord
		}
	}
	return out
}
