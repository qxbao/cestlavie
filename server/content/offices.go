package content

import (
	"fmt"
	"slices"
	"strings"
)

// Offices (ADR 0017): positions of state power on their own ladder above the Occupations, read from offices.yml.

// The two tracks of an Office row.
const (
	TrackPolitics = "politics"
	TrackArmy     = "army"
)

// The ways up an Office ladder; WayCoup is how a Life holds the top Office it seized.
const (
	WayElection    = "election"
	WayAppointment = "appointment"
	WayCourt       = "court"
	WayCoup        = "coup"
	// WayCommand is the bid verb of the army track in every row: a rank is sought from superiors, never from voters
	// (2026-12-02 playtest: a ROK officer's bids read "Vận động tranh cử").
	WayCommand = "command"
)

// The office hook actions of an outcome.
const (
	OfficeEnter   = "enter"
	OfficePromote = "promote"
	OfficeDemote  = "demote"
	OfficeLose    = "lose"
	OfficeSeize   = "seize" // a won Coup: the top Office of the politics track, held by way "coup"
)

// ExecutionCause is the death of a Life put to death by the state: allowed only on a bad outcome that also ends
// its Office (a failed Coup, a purge), never as a choice the player makes for themselves.
const ExecutionCause = "execution"

// OfficeBook is offices.yml.
type OfficeBook struct {
	Rules OfficeRules          `yaml:"rules"`
	Gates []OfficeGate         `yaml:"gates"`
	Ways  map[string]OfficeWay `yaml:"ways"`
	Rows  []*OfficeRow         `yaml:"polities"`
}

// OfficeRules are the numbers of the bid, the vote and the years in Office.
type OfficeRules struct {
	Group   OfficeGroup  `yaml:"group"`
	Odds    OfficeOdds   `yaml:"odds"`
	Reelect OfficeOdds   `yaml:"reelect"`
	Labels  []OddsLabel  `yaml:"labels"` // the words for the odds of a bid, by rising upper bound
	Growth  Growth       `yaml:"growth"` // applied each year in Office, times the rung (1 for the first Office)
	Enter   Growth       `yaml:"enter"`  // applied once on taking a higher Office, times its rung
	Dark    OfficeDark   `yaml:"dark"`
	Honest  OfficeHonest `yaml:"honest"`
	Retire  int          `yaml:"retire"` // the default age at which an Office is left
	// Aspirants are the Pursuits whose Lives see what an Office still asks before a bid opens.
	Aspirants []string    `yaml:"aspirants"`
	Locked    string      `yaml:"locked"`     // the line shown when a row closes Offices to the Life's sex
	Lines     OfficeLines `yaml:"lines"`      // the ledger lines of the system
	PriceStep float64     `yaml:"price_step"` // added to the price for each rank above the first, in median-income years
	// FailedRefund is the share of a failed bid's price the Life gets back (the gifts that were not yet handed over).
	FailedRefund float64    `yaml:"failed_refund"`
	Coup         OfficeCoup `yaml:"coup"`
	// Party is the ruling party of one-party Polities: there, a bid needs the Life to hold Fact (membership).
	Party OfficeParty `yaml:"party"`
	// Citizen: a Life living outside its Territory of birth bids for no Office until its Fact holds Value
	// (playtest 2026-12-01: a permanent resident became mayor of an American city).
	Citizen OfficeCitizen `yaml:"citizen"`
}

// OfficeCitizen: abroad, no Office is bid for unless the Fact has the Value; Text is the note that says so.
type OfficeCitizen struct {
	Fact  string `yaml:"fact"`
	Value string `yaml:"value"`
	Text  string `yaml:"text"`
}

// OfficeParty: in Polities, no Office is bid for without the Fact; Text is the note that says so.
type OfficeParty struct {
	Fact     string   `yaml:"fact"`
	Polities []string `yaml:"polities"`
	Text     string   `yaml:"text"`
}

// OfficeCoup says who may attempt a Coup where a row allows one: a holder of the army track at rung ArmyRank or
// above (1-based), or of the politics track at PoliticsRank or above with Power at least Power.
type OfficeCoup struct {
	ArmyRank     int `yaml:"army_rank"`
	PoliticsRank int `yaml:"politics_rank"`
	Power        int `yaml:"power"`
}

// OfficeGroup is the Spend & invest group the bids are shown in.
type OfficeGroup struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
	Text  string `yaml:"text"`
}

// OfficeOdds weigh a bid or a re-election: a base plus per-point weights, clamped to [Min, Max].
type OfficeOdds struct {
	Base      float64 `yaml:"base"`
	Power     float64 `yaml:"power"`
	Renown    float64 `yaml:"renown"`
	Relations float64 `yaml:"relations"`
	Patron    float64 `yaml:"patron"` // per living patron Figure
	Years     float64 `yaml:"years"`  // per year in the current Office beyond its minimum
	Heat      float64 `yaml:"heat"`   // per point of Heat (negative)
	Rank      float64 `yaml:"rank"`   // per rank of the target above the first (negative)
	Army      float64 `yaml:"army"`   // added to the step from the first army rung to the second, a general's (negative)
	Min       float64 `yaml:"min"`
	Max       float64 `yaml:"max"`
}

// OddsLabel names the odds below Below (the last one has no bound).
type OddsLabel struct {
	Below float64 `yaml:"below"`
	Text  string  `yaml:"text"`
}

// OfficeDark is what a bid costs a Life that came in by a dark gate: Heat, a Deed and a risk label.
type OfficeDark struct {
	Heat  int    `yaml:"heat"`
	Deed  string `yaml:"deed"`
	Title string `yaml:"title"` // the bid row's verb (Chạy chức)
}

// OfficeHonest records a Deed when a Life leaves an Office it held at least Years with Heat below HeatBelow, never
// having come in by a dark gate.
type OfficeHonest struct {
	Years     int    `yaml:"years"`
	HeatBelow int    `yaml:"heat_below"`
	Deed      string `yaml:"deed"`
}

// OfficeLines are the Vietnamese ledger lines of the system (%s is the Office title).
type OfficeLines struct {
	Won       string `yaml:"won"`
	Failed    string `yaml:"failed"`
	FailedWhy string `yaml:"failed_why"`
	Reelected string `yaml:"reelected"`
	Voted     string `yaml:"voted_out"`
	TermLimit string `yaml:"term_limit"`
	Retired   string `yaml:"retired"`
	Fallen    string `yaml:"fallen"` // the Polity or the Territory changed under the Office
	Lost      string `yaml:"lost"`
	Demoted   string `yaml:"demoted"`
	Promoted  string `yaml:"promoted"`
	Chance    string `yaml:"chance"` // the hint under a bid row (%s is the odds label)
	Seized    string `yaml:"seized"`
}

// OfficeWay is the bid row of a way up: its verb and the line under it.
type OfficeWay struct {
	Title string `yaml:"title"`
	Text  string `yaml:"text"`
}

// OfficeGate opens the first Office of a track: the top rank of one of the Occupations, or a Business at its
// leading size; Ways limits it to rows with those ways up; Dark marks a Life that comes in carrying its Heat.
type OfficeGate struct {
	Track       string   `yaml:"track"`
	Occupations []string `yaml:"occupations"`
	Business    bool     `yaml:"business"`
	Ways        []string `yaml:"ways"`
	Dark        bool     `yaml:"dark"`
}

// OfficeRow is the ladder of a Polity, or of a span of years inside it.
type OfficeRow struct {
	Polity  string `yaml:"polity"`
	From    int    `yaml:"from"` // 0: the Polity's own first year
	To      int    `yaml:"to"`   // 0: its last
	Way     string `yaml:"way"`
	Coup    bool   `yaml:"coup"`
	MenOnly bool   `yaml:"men_only"`
	Retire  int    `yaml:"retire"` // 0: rules.retire
	// Follows lists the Polities this row carries Offices over from (a dominion becoming a republic): an Office
	// held there is kept by id, as across the year spans of one Polity; any other change of Polity ends it.
	Follows  []string  `yaml:"follows"`
	Politics []*Office `yaml:"politics"`
	Army     []*Office `yaml:"army"`
	// Crossings let the holder of From (or a higher Office on its track) bid for To on the other track, or for a
	// higher Office of its own track past the rungs between (a Prime Minister who becomes General Secretary).
	Crossings []OfficeCrossing `yaml:"crossings"`
}

// Office is one rung of a track.
type Office struct {
	ID       string  `yaml:"id"`
	Title    string  `yaml:"title"`
	Pay      float64 `yaml:"pay"`       // the pay multiplier, as an Occupation rank's income
	MinYears int     `yaml:"min_years"` // years in the Office below it before a bid for this one
	Price    float64 `yaml:"price"`     // 0: the first rank's price plus rules.price_step per rank
	Term     int     `yaml:"term"`      // an elected Office faces a vote every Term years (0: no vote)
	Terms    int     `yaml:"terms"`     // the most terms in a row (0: no limit)
	// Retire (0: the row's) is the age at which this Office is left; the top of a one-party ladder (the Politburo,
	// the generals of the high command) serves past the age at which the cadres below it go.
	Retire int `yaml:"retire"`
	// Was lists the ids under which a Polity this row follows held the same post (Bí thư thứ nhất became Tổng Bí
	// thư in 1976): an Office of one of those ids is carried into this one when the Polity changes.
	Was []string `yaml:"was"`
}

type OfficeCrossing struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

// OfficeHook is the `office:` outcome hook: enter the first Office of Track (or rung Rank, 1-based), or promote,
// demote or lose the Office held.
type OfficeHook struct {
	Do    string `yaml:"do"`
	Track string `yaml:"track"`
	Rank  int    `yaml:"rank"`
}

// OfficeEnv is `office.*` in `when`: the Office held (ID "" and Rank 0 without one).
type OfficeEnv struct {
	ID    string `expr:"id"`
	Track string `expr:"track"`
	Rank  int    `expr:"rank"` // 1-based rung on the track
	Top   bool   `expr:"top"`  // the highest rung of the track
	Way   string `expr:"way"`
	Years int    `expr:"years"`
	Coup  bool   `expr:"coup"` // the row allows a Coup and the Life's Office and Power qualify (rules.coup)
}

// Track returns the ladder of track.
func (r *OfficeRow) Track(track string) []*Office {
	if track == TrackArmy {
		return r.Army
	}
	return r.Politics
}

// Find returns the track and 0-based rung of the Office id.
func (r *OfficeRow) Find(id string) (string, int) {
	for _, track := range []string{TrackPolitics, TrackArmy} {
		if i := slices.IndexFunc(r.Track(track), func(o *Office) bool { return o.ID == id || slices.Contains(o.Was, id) }); i >= 0 {
			return track, i
		}
	}
	return "", -1
}

// PriceOf is the price of rung i, in median-income years.
func (b *OfficeBook) PriceOf(ladder []*Office, i int) float64 {
	if ladder[i].Price > 0 {
		return ladder[i].Price
	}
	return ladder[0].Price + float64(i)*b.Rules.PriceStep
}

// RetireAge is the age at which the Office o (nil: any Office) of the row is left.
func (b *OfficeBook) RetireAge(r *OfficeRow, o *Office) int {
	if o != nil && o.Retire > 0 {
		return o.Retire
	}
	if r.Retire > 0 {
		return r.Retire
	}
	return b.Rules.Retire
}

// Label names a bid's odds in words.
func (b *OfficeBook) Label(odds float64) string {
	for _, l := range b.Rules.Labels {
		if l.Below == 0 || odds < l.Below {
			return l.Text
		}
	}
	return ""
}

// RowAt returns the Office row of the Polity in year, nil when none is declared.
func (b *Bundle) OfficeRowAt(polity string, year int) *OfficeRow {
	if b.Offices == nil {
		return nil
	}
	for _, r := range b.Offices.Rows {
		if r.Polity == polity && (r.From == 0 || year >= r.From) && (r.To == 0 || year <= r.To) {
			return r
		}
	}
	return nil
}

func (b *Bundle) loadOffices(raw []byte, bad func(error)) {
	if raw == nil {
		return
	}
	var book OfficeBook
	if err := decode(raw, &book); err != nil {
		bad(err)
		return
	}
	b.Offices = &book
	r := book.Rules
	if r.Group.ID == "" || r.Group.Title == "" || r.Retire <= 0 || !(0 <= r.FailedRefund && r.FailedRefund < 1) || r.Locked == "" || len(r.Labels) == 0 || r.Odds.Max <= r.Odds.Min {
		bad(fmt.Errorf("rules need a group id and title, a retirement age, a locked line, odds labels and odds min < max"))
	}
	l := r.Lines
	for name, line := range map[string]string{"won": l.Won, "failed": l.Failed, "reelected": l.Reelected, "voted_out": l.Voted,
		"term_limit": l.TermLimit, "retired": l.Retired, "fallen": l.Fallen, "lost": l.Lost, "demoted": l.Demoted, "promoted": l.Promoted, "chance": l.Chance, "seized": l.Seized} {
		if line == "" {
			bad(fmt.Errorf("rules.lines.%s is missing", name))
		}
	}
	for _, way := range []string{WayElection, WayAppointment, WayCourt, WayCommand} {
		if w := book.Ways[way]; w.Title == "" {
			bad(fmt.Errorf("ways.%s needs a title", way))
		}
	}
	if r.Dark.Title == "" || r.Dark.Deed == "" {
		bad(fmt.Errorf("rules.dark needs a title and a deed"))
	}
	for _, d := range []string{r.Dark.Deed, r.Honest.Deed} {
		if d != "" && !slices.Contains(b.Life.Deeds, d) {
			bad(fmt.Errorf("unknown deed %q", d))
		}
	}
	for i, g := range book.Gates {
		if g.Track != TrackPolitics && g.Track != TrackArmy || len(g.Occupations) == 0 && !g.Business {
			bad(fmt.Errorf("gate %d needs a track (politics or army) and Occupations or business", i))
		}
	}
	for _, row := range book.Rows {
		b.checkOfficeRow(row, bad)
	}
	b.checkOfficeCoverage(bad)
}

// checkOfficeCoverage requires an Office row for every year of every Polity, folded into one error.
func (b *Bundle) checkOfficeCoverage(bad func(error)) {
	var missing []string
	seen := map[string]bool{}
	for _, t := range b.World.Territories {
		for _, p := range t.Polities {
			if seen[p.ID] {
				continue
			}
			for y := p.From; y <= p.To; y++ {
				if b.OfficeRowAt(p.ID, y) == nil {
					missing = append(missing, fmt.Sprintf("%s (%d)", p.ID, y))
					seen[p.ID] = true
					break
				}
			}
		}
	}
	if len(missing) > 0 {
		bad(fmt.Errorf("no Office row for the Polities: %s", strings.Join(missing, ", ")))
	}
}

func (b *Bundle) checkOfficeRow(row *OfficeRow, bad func(error)) {
	name := fmt.Sprintf("polity %q (%d–%d)", row.Polity, row.From, row.To)
	if !b.World.HasPolity(row.Polity) {
		bad(fmt.Errorf("%s: unknown Polity", name))
	}
	switch row.Way {
	case WayElection, WayAppointment, WayCourt:
	default:
		bad(fmt.Errorf("%s: way %q is not election, appointment or court", name, row.Way))
	}
	for _, p := range row.Follows {
		if !b.World.HasPolity(p) || p == row.Polity {
			bad(fmt.Errorf("%s: follows %q, which is not another Polity", name, p))
		}
	}
	if len(row.Politics) == 0 {
		bad(fmt.Errorf("%s: needs a politics track", name))
	}
	seen := map[string]bool{}
	for _, track := range []string{TrackPolitics, TrackArmy} {
		for i, o := range row.Track(track) {
			switch {
			case o == nil || o.ID == "" || seen[o.ID]:
				bad(fmt.Errorf("%s: every Office needs a unique id", name))
				continue
			case o.Title == "" || o.Pay <= 0:
				bad(fmt.Errorf("%s: Office %q needs a title and a pay above 0", name, o.ID))
			case i == 0 && o.Price <= 0:
				bad(fmt.Errorf("%s: the first Office of the %s track needs a price", name, track))
			case o.Term < 0 || o.Terms < 0 || o.Terms > 0 && o.Term == 0:
				bad(fmt.Errorf("%s: Office %q: terms need a term", name, o.ID))
			}
			seen[o.ID] = true
		}
	}
	for _, c := range row.Crossings {
		ft, fi := row.Find(c.From)
		tt, ti := row.Find(c.To)
		if ft == "" || tt == "" || ft == tt && ti <= fi+1 {
			bad(fmt.Errorf("%s: crossing %s → %s must join two tracks or skip a rung upward", name, c.From, c.To))
		}
	}
}

func (b *Bundle) checkOfficeGates(bad func(error)) {
	if b.Offices == nil || len(b.Occupations) == 0 { // a sandbox without occupations.yml
		return
	}
	for i, g := range b.Offices.Gates {
		for _, id := range g.Occupations {
			if b.Occupation(id) == nil {
				bad(fmt.Errorf("gate %d: unknown Occupation %q", i, id))
			}
		}
	}
}

func (o *OfficeHook) check(b *Bundle) error {
	switch o.Do {
	case OfficeEnter:
		if o.Track != TrackPolitics && o.Track != TrackArmy || o.Rank < 0 {
			return fmt.Errorf("office enter needs a track (politics or army) and a rank of 1 or more, or none")
		}
	case OfficePromote, OfficeDemote, OfficeLose, OfficeSeize:
		if o.Track != "" || o.Rank != 0 {
			return fmt.Errorf("office %s takes no track or rank", o.Do)
		}
	default:
		return fmt.Errorf("office do %q is not enter, promote, demote, lose or seize", o.Do)
	}
	if b.Offices == nil {
		return fmt.Errorf("office hook without offices.yml")
	}
	return nil
}

// checkOfficePlaceholder requires a card that writes {office} (the title of the Office held) to need an Office in its
// `when`, so the placeholder is never left unfilled.
func checkOfficePlaceholder(e *Event) error {
	texts := []string{e.Title, e.Text}
	for _, o := range e.Outcomes {
		texts = append(texts, o.Text)
	}
	for _, c := range e.Choices {
		texts = append(texts, c.Label)
		for _, o := range c.Outcomes {
			texts = append(texts, o.Text)
		}
	}
	for _, t := range texts {
		if strings.Contains(t, "{office}") && !strings.Contains(e.When, "office.rank >= 1") && !strings.Contains(e.When, "office.top") {
			return fmt.Errorf("event %q writes {office} but its when does not need an Office (office.rank >= 1)", e.ID)
		}
	}
	return nil
}
