package engine_test

import (
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// driveTo plays a Soul on, answering every card with its first option, until the pending card is `id`.
func driveTo(t *testing.T, s *engine.Soul, log []string, id string) ([]string, bool) {
	t.Helper()
	for range 200 {
		s.AdvanceToDecision()
		p := s.Pending()
		if p == nil || s.Stage() != engine.StageLife {
			return log, false
		}
		if p.EventID == id {
			return log, true
		}
		log = append(log, p.Choices[0].ID)
		if _, err := s.Choose(p.Choices[0].ID); err != nil {
			t.Fatal(err)
		}
	}
	return log, false
}

func figureOf(l *engine.Life, role string) (engine.Figure, bool) {
	for _, f := range l.Figures() {
		if f.Alive && f.Role == role {
			return f, true
		}
	}
	return engine.Figure{}, false
}

// A card of the fixture arc (testdata/fixture/events/facts.yml) sets facts, a plan and a partner; later cards read
// the facts in their odds, the planned card arrives two years on, also after a reload from the choice log.
func TestLifeFactsPlanAndPartnerSurviveReload(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	birth := engine.Birth{Year: 1975, Territory: "uk"}
	reaches := func(seed uint64) (*engine.Soul, []string, bool) {
		s, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Error(err)
			return nil, nil, false
		}
		log, ok := driveTo(t, s, nil, "fx_facts_split")
		return s, log, ok
	}
	seed, ok := seedsearch.First(1, 200, func(seed uint64) bool { _, _, ok := reaches(seed); return ok })
	if !ok {
		t.Fatal("no seed reaches the first fixture card")
	}
	s, log, _ := reaches(seed)
	atSplit, startYear := slices.Clone(log), s.Life().Year()

	if _, err := s.Choose("mother"); err != nil {
		t.Fatal(err)
	}
	log = append(log, "mother")
	var labels []string
	for _, f := range s.Life().Facts() {
		labels = append(labels, f.Label)
	}
	if want := []string{"Cha mẹ đã ly hôn", "Sống cùng mẹ"}; !slices.Equal(labels, want) {
		t.Fatalf("facts after the choice = %v, want %v", labels, want)
	}
	if father, _ := figureOf(s.Life(), content.RoleFather); !father.Apart {
		t.Error("the father lives apart once the player lives with the mother")
	}

	// The plan: the next card arrives exactly two years later, whatever else was drawn in between.
	log, ok = driveTo(t, s, log, "fx_facts_next")
	if !ok || s.Life().Year() != startYear+2 {
		t.Fatalf("planned card not pending at %d (year %d)", startYear+2, s.Life().Year())
	}
	loved, err := s.Choose("love")
	if err != nil {
		t.Fatal(err)
	}
	if len(loved) != 1 || !strings.Contains(loved[0].Text, "nhà mẹ") {
		t.Errorf("the outcome reads facts.lives_with in its odds: %+v", loved)
	}
	log = append(log, "love")
	if p, ok := figureOf(s.Life(), content.RolePartner); !ok || p.Apart {
		t.Fatalf("the card adds a partner who is not apart: %+v", p)
	}
	log, ok = driveTo(t, s, log, "fx_facts_commit") // the `then` of the card above, gated by facts.dating and alive.partner
	if !ok {
		t.Fatal("the partner card did not follow")
	}
	if _, err := s.Choose("marry"); err != nil {
		t.Fatal(err)
	}
	log = append(log, "marry")
	if _, ok := figureOf(s.Life(), content.RolePartner); ok {
		t.Error("the partner became the spouse")
	}
	if _, ok := figureOf(s.Life(), content.RoleSpouse); !ok {
		t.Error("no spouse after promotion")
	}
	for _, f := range s.Life().Facts() {
		if f.ID == "dating" {
			t.Error("the dating fact was cleared by the wedding")
		}
	}

	// Reload from the choice log: same facts and roster; and a plan reloaded mid-way still fires on time.
	origin := s.Life().Origin()
	again, err := engine.ReplaySoul(c, seed, engine.Birth{Year: origin.Year, Territory: origin.Territory}, log)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(again.Life().Facts(), s.Life().Facts()) || len(again.Life().Figures()) != len(s.Life().Figures()) {
		t.Error("replay differs from the live Life")
	}
	midLog := append(slices.Clone(atSplit), "father")
	mid, err := engine.ReplaySoul(c, seed, engine.Birth{Year: origin.Year, Territory: origin.Territory}, midLog)
	if err != nil {
		t.Fatal(err)
	}
	midLog, ok = driveTo(t, mid, midLog, "fx_facts_next")
	if !ok || mid.Life().Year() != startYear+2 {
		t.Fatalf("after a reload the planned card is pending at year %d, want %d", mid.Life().Year(), startYear+2)
	}
	if _, err := mid.Choose("study"); err != nil {
		t.Fatal(err)
	}
	midLog = append(midLog, "study")
	if main, _ := mid.Life().Pursuit(); main != "study" {
		t.Errorf("pursuit hook: main = %q, want study", main)
	}
	// The Pursuit change is a ledger line like a player's one, and a reload keeps it.
	reloaded, err := engine.ReplaySoul(c, seed, engine.Birth{Year: origin.Year, Territory: origin.Territory}, midLog)
	if err != nil {
		t.Fatal(err)
	}
	var ledger []string
	for _, tk := range reloaded.TakenChoices() {
		if tk.Kind == "pursuit" {
			ledger = append(ledger, tk.Label)
		}
	}
	if !slices.Equal(ledger, []string{"study|"}) {
		t.Errorf("pursuit ledger lines = %v, want [study|]", ledger)
	}
}

// The love and family arc (content/events/love_family.yml): a Life that courts, proposes and chooses "Có con?" gets a
// spouse and a child; one that chooses to live without children is never given one, and the fact keeps the question away.
func TestLoveArcChildrenComeByChoice(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	play := func(seed uint64, prefer ...string) *engine.Life {
		l, err := engine.Start(c, seed, engine.Birth{Year: 1990, Territory: "uk"})
		if err != nil {
			t.Fatal(err)
		}
		for l.Status() != engine.Dead {
			if l.Status() == engine.Deciding {
				d := l.Pending()
				choice := d.Choices[0].ID
				if d.EventID == content.JobOfferID {
					choice = content.JobDeclineID
				}
				for _, want := range prefer {
					if slices.ContainsFunc(d.Choices, func(o engine.ChoiceOption) bool { return o.ID == want }) {
						choice = want
						break
					}
				}
				if _, err := l.Choose(choice); err != nil {
					t.Fatal(err)
				}
				continue
			}
			at := l.Year()
			if err := l.SetPursuit(at, c.DefaultPursuit().ID, ""); err != nil && l.Year() == at && l.Status() == engine.Running {
				t.Fatal(err)
			}
		}
		return l
	}
	children := func(l *engine.Life) (n int) {
		for _, f := range l.Figures() {
			if f.Role == content.RoleChild {
				n++
			}
		}
		return n
	}
	has := func(l *engine.Life, id string) bool {
		return slices.ContainsFunc(l.Facts(), func(f engine.FactView) bool { return f.ID == id })
	}
	var withChild, childfree int
	for seed := uint64(1); seed <= 150 && (withChild == 0 || childfree == 0); seed++ {
		if l := play(seed, "try", "propose", "modest", "have", "later"); children(l) > 0 {
			withChild++
		}
		if l := play(seed, "try", "propose", "modest", "never", "enough"); has(l, "childfree") {
			childfree++
			if n := children(l); n != 0 {
				t.Fatalf("seed %d chose to live without children and still has %d", seed, n)
			}
		}
	}
	if withChild == 0 || childfree == 0 {
		t.Fatalf("no seed married and chose children (%d) or chose to live without them (%d)", withChild, childfree)
	}
}

// The fertility timeline (content/events/love_family_ext.yml): a couple that keeps trying for a child and has none after
// two years is offered treatment, adoption, waiting or a life without children.
func TestLoveArcFertilityOptionsAfterTwoYearsTrying(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	for seed := uint64(1); seed <= 200; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{Year: 1990, Territory: "uk"})
		if err != nil {
			t.Fatal(err)
		}
		var sawYearTwo, sawOptions bool
		for l.Status() != engine.Dead && !sawOptions {
			if l.Status() != engine.Deciding {
				at := l.Year()
				if err := l.SetPursuit(at, c.DefaultPursuit().ID, ""); err != nil && l.Year() == at && l.Status() == engine.Running {
					t.Fatal(err)
				}
				continue
			}
			d := l.Pending()
			sawYearTwo = sawYearTwo || d.EventID == "love_try_year2"
			sawOptions = d.EventID == "love_fertility_options"
			choice := d.Choices[0].ID
			if d.EventID == content.JobOfferID {
				choice = content.JobDeclineID
			}
			for _, want := range []string{"try", "propose", "modest", "have", "keep", "without"} {
				if slices.ContainsFunc(d.Choices, func(o engine.ChoiceOption) bool { return o.ID == want }) {
					choice = want
					break
				}
			}
			if _, err := l.Choose(choice); err != nil {
				t.Fatal(err)
			}
		}
		if sawOptions {
			if !sawYearTwo {
				t.Fatalf("seed %d reached the fertility options without the second year of trying", seed)
			}
			return
		}
	}
	t.Fatal("no seed tried for a child for two years without one")
}

// A fact with an `at_birth` draw is set when the Life is born, by the row whose `when` holds: with the family trade
// rows raised to certainty, every urban Life is born into a grocery and every rural one into a rice mill.
func TestFactsDrawnAtBirthFollowTheirConditions(t *testing.T) {
	files := shippedContent(t)
	raw := string(files["facts.yml"].Data)
	for _, row := range []string{"{ value: grocery, share: 0.1,", "{ value: rice_mill, share: 0.03,"} {
		if !strings.Contains(raw, row) {
			t.Fatalf("facts.yml no longer has the row %q", row)
		}
		raw = strings.Replace(raw, row, strings.Split(row, "share:")[0]+"share: 1,", 1)
	}
	files["facts.yml"].Data = []byte(raw)
	c := fixtureBundle(t, files)
	want := map[string]string{"urban": "grocery", "rural": "rice_mill"}
	seen := map[string]int{}
	for seed := uint64(1); seed <= 40; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{Territory: "uk", Year: 1900})
		if err != nil {
			t.Fatal(err)
		}
		kind := l.Residence().Kind
		got := ""
		for _, f := range l.Facts() {
			if f.ID == "family_trade" {
				got = f.Value
			}
		}
		wantTrade := want[kind]
		if l.Origin().IncomeFifth == 1 { // the poorest fifth draws no family business (2026-12-03 playtest)
			wantTrade = ""
		}
		if got != wantTrade {
			t.Fatalf("seed %d: a %s Life was born with family_trade %q, want %q", seed, kind, got, wantTrade)
		}
		seen[kind]++
	}
	if seen["urban"] == 0 || seen["rural"] == 0 {
		t.Fatalf("the seeds gave only %v Lives; widen the search", seen)
	}
}
