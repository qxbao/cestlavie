package engine

import (
	"fmt"
	"slices"
	"strings"

	"cestlavie/server/content"
)

// Offices (ADR 0017): positions of state power on a ladder above the Occupations. A Life climbs by bidding from
// the Spend & invest group the table names (one attempt a year), holds an Office for its pay and cards, and loses
// it to a vote, a hook of a card, retirement or a change of Polity.

const (
	officeBidStream  = 0x6a09e667f3bcc909
	officeVoteStream = 0xbb67ae8584caa73b
)

// OfficeView is the Office held, for the Work view.
type OfficeView struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Track string `json:"track"`
	Rank  int    `json:"rank"` // 1-based
	Top   bool   `json:"top,omitempty"`
	Way   string `json:"way,omitempty"`
}

type officeState struct {
	row       *content.OfficeRow // nil without an Office
	track     string
	rank      int // 0-based rung on the track
	since     int // first year in this Office
	termStart int
	terms     int // terms begun in a row in this Office
	way       string
	dark      bool   // came in by a dark gate: every bid costs Heat and a Deed
	entered   int    // first year in any Office of this run
	bidYear   int    // the year of the last bid (one a year)
	last      string // the title of the Office last left, for {office} in the outcome that ended it
}

func (o *officeState) held() bool { return o.row != nil }

func (o *officeState) office() *content.Office { return o.row.Track(o.track)[o.rank] }

// officeTarget is an Office the Life may bid for now.
type officeTarget struct {
	track string
	rank  int
	dark  bool
}

func (l *Life) officeRow(year int) *content.OfficeRow {
	return l.c.OfficeRowAt(l.terr.PolityAt(year).ID, year)
}

func (l *Life) setOfficeEnv(env *content.Env, year int) {
	o := &l.office
	if !o.held() {
		env.Office = content.OfficeEnv{}
		return
	}
	ladder := o.row.Track(o.track)
	env.Office = content.OfficeEnv{ID: ladder[o.rank].ID, Track: o.track, Rank: o.rank + 1, Top: o.rank == len(ladder)-1,
		Way: o.way, Years: year - o.since + 1}
	if c := l.c.Offices.Rules.Coup; o.row.Coup && o.row == l.officeRow(year) && o.way != content.WayCoup {
		env.Office.Coup = o.track == content.TrackArmy && c.ArmyRank > 0 && o.rank+1 >= c.ArmyRank ||
			o.track == content.TrackPolitics && c.PoliticsRank > 0 && o.rank+1 >= c.PoliticsRank && l.stats.Power >= c.Power
	}
}

// OfficeHeld returns the Office the Life holds, nil without one.
func (l *Life) OfficeHeld() *OfficeView {
	o := &l.office
	if !o.held() {
		return nil
	}
	off := o.office()
	return &OfficeView{ID: off.ID, Title: off.Title, Track: o.track, Rank: o.rank + 1, Top: o.rank == len(o.row.Track(o.track))-1, Way: o.way}
}

// officeGates returns the tracks whose first Office the Life may bid for (dark when only a dark gate opens it).
func (l *Life) officeGates(row *content.OfficeRow) []officeTarget {
	book := l.c.Offices
	var out []officeTarget
	for _, g := range book.Gates {
		if len(row.Track(g.Track)) == 0 || len(g.Ways) > 0 && !slices.Contains(g.Ways, row.Way) {
			continue
		}
		open := g.Business && slices.ContainsFunc(l.investment.businesses, func(b ownedBusiness) bool {
			return b.Scale >= l.c.Investment.BusinessRules.LeadingScale
		})
		if job := l.work.job; job != nil && l.work.rank == len(job.Ranks)-1 && slices.Contains(g.Occupations, job.ID) {
			open = true
		}
		if !open {
			continue
		}
		if i := slices.IndexFunc(out, func(t officeTarget) bool { return t.track == g.Track }); i >= 0 {
			out[i].dark = out[i].dark && g.Dark
			continue
		}
		out = append(out, officeTarget{track: g.Track, dark: g.Dark})
	}
	return out
}

// officeLocked reports whether the row closes Offices to the Life's sex.
func (l *Life) officeLocked(row *content.OfficeRow) bool {
	return row.MenOnly && l.origin.Sex == "female"
}

// officeTargets lists the Offices the Life may bid for in year.
func (l *Life) officeTargets(year int) []officeTarget {
	if l.c.Offices == nil || year-l.birthYear < adultAge || l.work.retired || l.confinement() != "" {
		return nil
	}
	row := l.officeRow(year)
	if row == nil || l.officeLocked(row) {
		return nil
	}
	if l.partyBarred(year) || l.foreignBarred() {
		return nil
	}
	// An Office the Life is already too old to hold is never offered (2026-11-30 playtest: a 76-year-old paid for a
	// district chair that retires at 65 and was sent home the next year).
	young := func(ts []officeTarget) []officeTarget {
		return slices.DeleteFunc(ts, func(t officeTarget) bool {
			return year-l.birthYear >= l.c.Offices.RetireAge(row, row.Track(t.track)[t.rank])
		})
	}
	o := &l.office
	if !o.held() {
		return young(l.officeGates(row))
	}
	var out []officeTarget
	years := year - o.since + 1
	if ladder := row.Track(o.track); o.rank+1 < len(ladder) && years >= ladder[o.rank+1].MinYears {
		out = append(out, officeTarget{track: o.track, rank: o.rank + 1, dark: o.dark})
	}
	for _, c := range row.Crossings {
		ft, fi := row.Find(c.From)
		tt, ti := row.Find(c.To)
		t := officeTarget{track: tt, rank: ti, dark: o.dark}
		// A crossing to the rank the ladder already leads to is offered once (2026-12-01 playtest: "Ủy viên Bộ Chính
		// trị" was listed twice for a minister).
		if ft == o.track && o.rank >= fi && !(tt == o.track && o.rank >= ti) && years >= row.Track(tt)[ti].MinYears && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return young(out)
}

// officeOdds is the chance a bid for t succeeds.
func (l *Life) officeOdds(env content.Env, t officeTarget) float64 {
	r := l.c.Offices.Rules.Odds
	years := 0
	if l.office.held() {
		// Seniority helps for five years beyond the minimum, then no more: waiting alone does not make a general.
		years = min(5, max(0, env.Year-l.office.since+1-l.officeRow(env.Year).Track(t.track)[t.rank].MinYears))
	}
	p := r.Base + float64(env.Power)*r.Power + float64(env.Renown)*r.Renown + float64(env.Relations)*r.Relations +
		float64(env.Alive[content.RolePatron])*r.Patron + float64(years)*r.Years + float64(env.Heat)*r.Heat + float64(t.rank)*r.Rank
	if t.track == content.TrackArmy && t.rank == 1 {
		p += r.Army // the step from the first rung to a general's: few colonels become one
	}
	return min(r.Max, max(r.Min, p))
}

func (l *Life) officeVerb(row *content.OfficeRow, track string, dark bool) content.OfficeWay {
	way := row.Way
	if track == content.TrackArmy {
		way = content.WayCommand // a rank is sought from superiors, whatever way the row's politics take
	}
	if dark {
		return content.OfficeWay{Title: l.c.Offices.Rules.Dark.Title, Text: l.c.Offices.Ways[way].Text}
	}
	return l.c.Offices.Ways[way]
}

// officeOptions are the bid rows of the Spend & invest panel.
func (l *Life) officeOptions(env content.Env) []SpendOption {
	targets := l.officeTargets(env.Year)
	book := l.c.Offices
	row := l.officeRow(env.Year)
	if len(targets) == 0 && book != nil && row != nil && l.officeLocked(row) && !l.office.held() && len(l.officeGates(row)) > 0 {
		// A gate is open but the row closes Offices to women: one row saying so, never affordable.
		return []SpendOption{{ID: "locked", ChoiceID: investmentAction(env.Year, "office", "locked"), Kind: "office",
			Title: book.Rules.Group.Title, Hint: book.Rules.Locked, Group: book.Rules.Group.ID,
			GroupTitle: book.Rules.Group.Title, GroupText: book.Rules.Group.Text, Variant: book.Rules.Group.Title}}
	}
	if len(targets) == 0 {
		return l.officeRequirements(env)
	}
	taken := l.office.bidYear == env.Year
	var out []SpendOption
	for _, t := range targets {
		ladder := row.Track(t.track)
		off := ladder[t.rank]
		price := book.PriceOf(ladder, t.rank) * l.market.medianIncome
		verb := l.officeVerb(row, t.track, t.dark)
		risk := RiskMedium
		if t.dark {
			risk = RiskHigh
		}
		o := SpendOption{
			ID: t.track + "." + off.ID, ChoiceID: investmentAction(env.Year, "office", t.track+"."+off.ID), Kind: "office",
			Title: verb.Title + ": " + off.Title, Price: price, Dark: t.dark, Risk: risk,
			Affordable: !taken && l.money.Savings >= price, Taken: taken,
			// The retirement age of the post is told up front (2026-12-01 playtest: a Politburo member reached at 74
			// was sent home at 75, a year short of the two the top post asks, and never knew it was a race).
			Hint: fmt.Sprintf(book.Rules.Lines.Chance, book.Label(l.officeOdds(env, t))) +
				fmt.Sprintf(" Chức này giữ được đến %d tuổi.", book.RetireAge(row, off)),
			Group: book.Rules.Group.ID, GroupTitle: book.Rules.Group.Title, GroupText: book.Rules.Group.Text, Variant: off.Title,
		}
		if !taken && price > l.money.Savings {
			o.Shortfall = price - max(0, l.money.Savings)
		}
		out = append(out, o)
	}
	if l.office.held() { // the next rung may still be some years away
		out = append(out, l.officeRequirements(env)...)
	}
	return out
}

// partyBarred reports whether the Polity of the year lets only Party members bid and the Life is not one.
func (l *Life) partyBarred(year int) bool {
	p := l.c.Offices.Rules.Party
	return p.Fact != "" && slices.Contains(p.Polities, l.terr.PolityAt(year).ID) && l.facts[p.Fact] == ""
}

// foreignBarred reports whether the Life lives outside its Country of birth without the citizenship there (a move
// between the Territories of one Country, such as North to South Vietnam in 1954, bars nothing).
func (l *Life) foreignBarred() bool {
	c := l.c.Offices.Rules.Citizen
	if c.Fact == "" || l.terr.ID == l.origin.Territory || l.facts[c.Fact] == c.Value {
		return false
	}
	home := l.c.World.Territory(l.origin.Territory)
	return home == nil || home.Country != l.terr.Country
}

// officeRequirements are the rows that say what is still missing before a bid opens: the top rank of a gate
// Occupation, or the years to hold the current Office before the next one. They are never affordable; they only
// tell the player the way (2026-11-30 playtest: two would-be leaders never learned what the ladder asked).
func (l *Life) officeRequirements(env content.Env) []SpendOption {
	book := l.c.Offices
	if book == nil || env.Age < adultAge || l.work.retired || l.confinement() != "" {
		return nil
	}
	row := l.officeRow(env.Year)
	if row == nil || l.officeLocked(row) {
		return nil
	}
	if aspirants := book.Rules.Aspirants; !slices.Contains(aspirants, l.main) && !slices.Contains(aspirants, l.second) && !l.office.held() {
		return nil
	}
	row2 := func(id, hint string) SpendOption {
		return SpendOption{ID: "require." + id, ChoiceID: investmentAction(env.Year, "office", "require."+id), Kind: "office",
			Title: book.Rules.Group.Title, Hint: hint, Group: book.Rules.Group.ID, GroupTitle: book.Rules.Group.Title,
			GroupText: book.Rules.Group.Text, Variant: "điều kiện"}
	}
	var out []SpendOption
	if l.partyBarred(env.Year) && env.Age < book.RetireAge(row, nil) {
		out = append(out, row2("party", book.Rules.Party.Text))
	}
	if l.foreignBarred() && env.Age < book.RetireAge(row, nil) {
		out = append(out, row2("citizen", book.Rules.Citizen.Text))
	}
	if o := &l.office; o.held() {
		// The next rung and every crossing from the post (2026-12-01 playtest: a Politburo member was told only of
		// the Prime Minister's post, not of the way to General Secretary).
		ladder := row.Track(o.track)
		var next []officeTarget
		if o.rank+1 < len(ladder) {
			next = append(next, officeTarget{track: o.track, rank: o.rank + 1})
		}
		for _, c := range row.Crossings {
			ft, fi := row.Find(c.From)
			tt, ti := row.Find(c.To)
			if t := (officeTarget{track: tt, rank: ti}); ft == o.track && o.rank >= fi && !(tt == o.track && o.rank >= ti) && !slices.Contains(next, t) {
				next = append(next, t)
			}
		}
		retire := book.RetireAge(row, o.office())
		for _, t := range next {
			off := row.Track(t.track)[t.rank]
			left := off.MinYears - (env.Year - o.since + 1)
			if left <= 0 {
				continue
			}
			hint := fmt.Sprintf("Muốn lên %s, bạn cần giữ chức hiện nay thêm %d năm.", off.Title, left)
			if env.Age+left >= retire {
				hint += fmt.Sprintf(" Nhưng chức hiện nay chỉ giữ được đến %d tuổi, nên bạn sẽ không kịp.", retire)
			} else {
				hint += fmt.Sprintf(" Chức hiện nay giữ được đến %d tuổi.", retire)
			}
			id := o.track // the ladder's own next rung keeps the track's id
			if t.track != o.track || t.rank != o.rank+1 {
				id = t.track + "." + off.ID
			}
			out = append(out, row2(id, hint))
		}
		return out
	}
	// The gate of the Life's own Occupation speaks first, so a corrupt cadre is told about its own ladder, not the
	// civil servant's (2026-11-30 playtest).
	gates := slices.Clone(book.Gates)
	slices.SortStableFunc(gates, func(a, b content.OfficeGate) int {
		in := func(g content.OfficeGate) bool {
			return l.work.job != nil && slices.Contains(g.Occupations, l.work.job.ID)
		}
		switch {
		case in(a) && !in(b):
			return -1
		case in(b) && !in(a):
			return 1
		}
		return 0
	})
	for _, g := range gates {
		ladder := row.Track(g.Track)
		inGate := l.work.job != nil && slices.Contains(g.Occupations, l.work.job.ID)
		if len(ladder) == 0 || g.Business || g.Dark && !inGate || len(g.Ways) > 0 && !slices.Contains(g.Ways, row.Way) ||
			env.Age >= book.RetireAge(row, ladder[0]) {
			continue
		}
		if slices.ContainsFunc(out, func(o SpendOption) bool { return o.ID == "require."+g.Track }) {
			continue
		}
		if job := l.work.job; inGate && l.work.rank == len(job.Ranks)-1 {
			continue // the rank is reached: only another condition (the Party) is missing, and its own row says so
		}
		var hint string
		if job := l.work.job; job != nil && slices.Contains(g.Occupations, job.ID) {
			top := job.Ranks[len(job.Ranks)-1].Name
			hint = fmt.Sprintf("Muốn chạy chức %s, bạn cần lên tới bậc %s trong nghề %s; hiện bạn là %s.",
				ladder[0].Title, strings.ToLower(top), strings.ToLower(job.Name), strings.ToLower(job.Ranks[l.work.rank].Name))
		} else {
			var names []string
			for _, id := range g.Occupations {
				if o := l.c.Occupation(id); o != nil {
					names = append(names, strings.ToLower(o.Name))
				}
			}
			if len(names) == 0 {
				continue
			}
			hint = fmt.Sprintf("Muốn chạy chức %s, bạn cần đứng đầu một nghề như: %s.", ladder[0].Title, strings.Join(names, ", "))
		}
		out = append(out, row2(g.Track, hint))
	}
	return out
}

// bidOffice takes a bid row: it pays the price, then wins the Office or not.
func (l *Life) bidOffice(action, id string) ([]Entry, error) {
	year := l.money.Year
	track, offID, _ := strings.Cut(id, ".")
	row := l.officeRow(year)
	var target *officeTarget
	for _, t := range l.officeTargets(year) {
		if t.track == track && row.Track(track)[t.rank].ID == offID {
			target = &t
		}
	}
	if target == nil || l.office.bidYear == year {
		return nil, fmt.Errorf("office bid %q is unavailable", id)
	}
	book := l.c.Offices
	ladder := row.Track(track)
	price := book.PriceOf(ladder, target.rank) * l.market.medianIncome
	if price > l.money.Savings {
		return nil, fmt.Errorf("savings do not cover the bid %q", id)
	}
	env := l.envAt(year)
	odds := l.officeOdds(env, *target)
	l.office.bidYear = year
	verb := l.officeVerb(row, track, target.dark)
	entry := Entry{EventID: action, Title: verb.Title + ": " + ladder[target.rank].Title, MoneyChange: -price}
	l.changeMoney(-price)
	if target.dark {
		dark := book.Rules.Dark
		l.apply(content.StatHeat, dark.Heat)
		entry.Effects = append(entry.Effects, Effect{Stat: content.StatHeat, Delta: dark.Heat})
		l.deeds = append(l.deeds, Deed{Year: year, Age: year - l.birthYear, Kind: dark.Deed, EventID: action})
	}
	if l.workRand(year, officeBidStream).Float64() >= odds {
		// Part of a failed bid comes back: with the whole price lost, a district chief needed years of savings for
		// each try and never climbed a second rung (2026-12-01 and 2026-12-02 playtests).
		if back := price * book.Rules.FailedRefund; back > 0 {
			l.changeMoney(back)
			entry.MoneyChange += back
		}
		entry.Text = joinLines(verb.Text, book.Rules.Lines.Failed)
		entry.Explanation = book.Rules.Lines.FailedWhy
	} else {
		dark := target.dark || l.office.held() && l.office.dark
		l.takeOffice(row, track, target.rank, row.Way, dark, year+1)
		entry.Text = joinLines(verb.Text, fmt.Sprintf(book.Rules.Lines.Won, ladder[target.rank].Title))
	}
	l.refreshInvestmentYear()
	return []Entry{entry}, nil
}

func joinLines(a, b string) string {
	if a == "" {
		return b
	}
	return a + " " + b
}

// takeOffice puts the Life in rung rank of track from year on.
func (l *Life) takeOffice(row *content.OfficeRow, track string, rank int, way string, dark bool, year int) {
	entered := l.office.entered
	if !l.office.held() {
		entered = year
	}
	if !l.office.held() || l.office.track != track || rank > l.office.rank { // a higher Office: its standing comes at once
		l.officeGrowth(l.c.Offices.Rules.Enter, rank+1)
	}
	bid := l.office.bidYear
	l.office = officeState{row: row, track: track, rank: rank, since: year, termStart: year, way: way, dark: dark, entered: entered, bidYear: bid}
}

// officeGrowth applies an Office's stats and Skills, times the rung (a President gains more than a mayor).
func (l *Life) officeGrowth(g content.Growth, rung int) {
	for _, stat := range sortedKeys(g.Stats) {
		l.apply(stat, g.Stats[stat]*rung)
	}
	for _, skill := range sortedKeys(g.Skills) {
		l.growSkill(skill, g.Skills[skill]*rung)
	}
}

// leaveOffice ends the Office with line, recording the Deed of an honest run when it was one.
func (l *Life) leaveOffice(line string, e *Entry) {
	o := &l.office
	if !o.held() {
		return
	}
	h := l.c.Offices.Rules.Honest
	if h.Deed != "" && !o.dark && l.year-o.entered+1 >= h.Years && l.stats.Heat < h.HeatBelow {
		l.deeds = append(l.deeds, Deed{Year: l.year, Age: l.Age(), Kind: h.Deed, EventID: "office_left"})
	}
	title := o.office().Title
	*o = officeState{bidYear: o.bidYear, last: title}
	e.Text = joinLines(e.Text, fmt.Sprintf(line, title))
}

// advanceOffice runs a year in Office: the change of Polity, retirement, growth and the vote at the end of a term.
func (l *Life) advanceOffice() []Entry {
	o := &l.office
	if !o.held() {
		return nil
	}
	lines := l.c.Offices.Rules.Lines
	e := Entry{EventID: "office", Title: o.office().Title}
	if row := l.officeRow(l.year); row != o.row {
		l.carryOffice(row, &e)
	}
	switch {
	case !o.held():
	case l.confinement() == content.FactInPrison:
		// A sentence ends the Office (2026-11-30 playtest: a director convicted in 2025 kept the post to 2030).
		l.leaveOffice(lines.Lost, &e)
	case l.work.retired || l.Age() >= l.c.Offices.RetireAge(o.row, o.office()):
		l.leaveOffice(lines.Retired, &e)
		// The line says the holder retires: the trade under the Office ends too (2026-12-01 playtest: a Politburo
		// member sent home at 75 worked on to 95, past every retirement card's window).
		// A holder with no trade under the Office retires too, so the retirement card and pension follow
		// (2026-12-02 playtest: the retirement card of a General Secretary came two years after the line).
		l.hookRetire(content.RetireFull, &e)
	}
	if !o.held() {
		return []Entry{e}
	}
	l.officeGrowth(l.c.Offices.Rules.Growth, o.rank+1)
	off := o.office()
	if off.Term == 0 || o.way == content.WayCoup || l.year-o.termStart+1 < off.Term {
		return nil
	}
	o.terms++
	if off.Terms > 0 && o.terms >= off.Terms {
		l.leaveOffice(lines.TermLimit, &e)
		return []Entry{e}
	}
	r := l.c.Offices.Rules.Reelect
	env := l.env()
	p := min(r.Max, max(r.Min, r.Base+float64(env.Power)*r.Power+float64(env.Renown)*r.Renown+
		float64(env.Relations)*r.Relations+float64(env.Heat)*r.Heat))
	if l.workRand(l.year, officeVoteStream).Float64() >= p {
		l.leaveOffice(lines.Voted, &e)
		return []Entry{e}
	}
	o.termStart = l.year + 1
	e.Text = fmt.Sprintf(lines.Reelected, off.Title)
	return []Entry{e}
}

// carryOffice moves the Office into row, the year's new row: across the year spans of one Polity, or into a Polity
// that follows the old one, the Office of the same id is kept; otherwise it falls with the old Polity.
func (l *Life) carryOffice(row *content.OfficeRow, e *Entry) {
	o := &l.office
	if row != nil && (row.Polity == o.row.Polity || slices.Contains(row.Follows, o.row.Polity)) {
		if track, rank := row.Find(o.office().ID); track != "" {
			o.row, o.track, o.rank = row, track, rank
			if o.way != content.WayCoup {
				o.way = row.Way
			}
			return
		}
	}
	l.leaveOffice(l.c.Offices.Rules.Lines.Fallen, e)
}

// hookOffice applies an outcome's `office:` hook.
func (l *Life) hookOffice(h *content.OfficeHook, e *Entry) {
	if h == nil || l.c.Offices == nil {
		return
	}
	lines := l.c.Offices.Rules.Lines
	o := &l.office
	switch h.Do {
	case content.OfficeEnter:
		row := l.officeRow(l.year)
		if row == nil || len(row.Track(h.Track)) == 0 {
			return
		}
		rank := min(max(h.Rank, 1), len(row.Track(h.Track))) - 1
		l.takeOffice(row, h.Track, rank, row.Way, o.held() && o.dark, l.year+1)
		e.Text = joinLines(e.Text, fmt.Sprintf(lines.Won, o.office().Title))
	case content.OfficePromote:
		if o.held() && o.rank+1 < len(o.row.Track(o.track)) {
			l.takeOffice(o.row, o.track, o.rank+1, o.way, o.dark, l.year+1)
			e.Text = joinLines(e.Text, fmt.Sprintf(lines.Promoted, o.office().Title))
		}
	case content.OfficeDemote:
		if o.held() && o.rank > 0 {
			l.takeOffice(o.row, o.track, o.rank-1, o.way, o.dark, l.year+1)
			e.Text = joinLines(e.Text, fmt.Sprintf(lines.Demoted, o.office().Title))
		} else {
			l.leaveOffice(lines.Lost, e)
		}
	case content.OfficeLose:
		l.leaveOffice(lines.Lost, e)
	case content.OfficeSeize:
		row := l.officeRow(l.year)
		if row == nil || !o.held() {
			return
		}
		top := len(row.Politics) - 1
		l.takeOffice(row, content.TrackPolitics, top, content.WayCoup, o.dark, l.year+1)
		e.Text = joinLines(e.Text, fmt.Sprintf(lines.Seized, row.Politics[top].Title))
	}
}

// officeTitle is the title {office} stands for: the Office held, else the one last left.
func (l *Life) officeTitle() string {
	if l.office.held() {
		return l.office.office().Title
	}
	return l.office.last
}

// officePay is the pay multiplier of the Office held, 0 without one.
func (l *Life) officePay() float64 {
	if !l.office.held() {
		return 0
	}
	return l.office.office().Pay
}
