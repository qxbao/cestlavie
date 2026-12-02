package engine_test

import (
	"math"
	"path"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// futureSandbox loads the shipped content with the World Line scenarios and their cards swapped for the ones given.
// Without keepEvents, keep the Anomalies and the loan cards required by life.yml.
func futureSandbox(t *testing.T, scenarios, cards string, keepEvents bool) *content.Bundle {
	t.Helper()
	files := shippedContent(t)
	var drop []string
	for name := range files {
		if strings.HasPrefix(name, "events/future_") || strings.HasPrefix(name, "events/world_shift") { // cards of the shipped scenarios
			drop = append(drop, name)
		}
	}
	if !keepEvents {
		// The stripped scenario fixture omits the Occupation ladders and their cards.
		drop = append(drop, "occupations.yml")
		for name := range files {
			dir, base := path.Split(name)
			switch {
			case dir != "events/":
			case base == "anomalies.yml", base == "debt.yml", base == "emigration.yml", base == "emigration_life.yml", base == "business.yml", base == "love_family.yml", base == "love_family_ext.yml", base == "illness.yml", base == "late_life.yml", base == "assisted_dying.yml", base == "business_arc_b.yml", base == "emigration_arc_b.yml", base == "work_arc_b.yml", base == "adult_education.yml", base == "gang_ops.yml", base == "office_party.yml", base == "path_monk.yml", base == "faith.yml", base == "prison.yml", base == "imprint_lines.yml", base == "imprint_lines_summits.yml", base == "homeward.yml", base == "graft_audit.yml", base == "paths_shared.yml", base == "courts_trials.yml": // the spends, illness arcs and the debt prison answer plan their cards; the shipped Imprints name the Hidden line cards
			default:
				drop = append(drop, name)
			}
		}
	}
	for _, name := range drop {
		delete(files, name)
	}
	files["future/scenarios.yml"] = &fstest.MapFile{Data: []byte(scenarios)}
	if cards != "" {
		files["events/future_test.yml"] = &fstest.MapFile{Data: []byte(cards)}
	}
	b, err := content.Load(files)
	if err != nil {
		t.Fatalf("sandbox content must be valid: %v", err)
	}
	return b
}

// live plays a Life to its death, taking the first option of every card, and returns the years it saw.
func live(t *testing.T, l *engine.Life) []engine.Year {
	t.Helper()
	var years []engine.Year
	for l.Status() != engine.Dead {
		years = append(years, l.Advance()...)
		if p := l.Pending(); p != nil {
			if _, err := l.Choose(p.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	return years
}

// Every Life of a Soul in one Kalpa sees the same World Line; other Souls and other Kalpas draw their own.
func TestWorldLineIsFixedPerSoulAndKalpa(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	distinct := map[string]bool{}
	var turned bool
	for soul := uint64(1); soul <= 40; soul++ {
		line := func(life uint64, kalpa int) string {
			l, err := engine.StartWith(c, 1000+life, engine.Birth{Year: 1950, Territory: "usa"}, engine.Mods{Kalpa: kalpa, WorldSeed: soul})
			if err != nil {
				t.Fatal(err)
			}
			return strings.Join(l.WorldLine(), ",")
		}
		if a, b := line(1, 1), line(2, 1); a != b {
			t.Fatalf("two Lives of Soul %d in one Kalpa must see one World Line: %q vs %q", soul, a, b)
		}
		distinct[line(1, 1)] = true
		turned = turned || line(1, 1) != line(1, 2)
	}
	if len(distinct) < 10 || !turned {
		t.Fatalf("Souls and Kalpas must draw different futures: %d distinct lines, a Kalpa changed one: %v", len(distinct), turned)
	}
}

const stormScenario = `scenarios:
  - id: test_storm
    name: Bão thử
    text: Một kịch bản thử nghiệm.
    probability: 1
    years: [2030, 2040]
    territories: [usa]
    modifiers: { mortality: MORTALITY }
`

const stormCard = `- id: test_storm_card
  status: draft
  title: Thẻ bão thử
  text: Gió nổi lên.
  scenario: test_storm
  weight: 1000
  outcomes:
    - { weight: 1, text: Bạn trú mưa. }
`

func TestScenarioBendsMoneyAndCardConditions(t *testing.T) {
	t.Parallel()
	scenario := strings.Replace(stormScenario, "[2030, 2040]", "[2030, 2030]", 1)
	scenario = strings.Replace(scenario, "mortality: MORTALITY", "gdp: 0.75, gini: 0.03", 1)
	card := strings.Replace(stormCard, "  weight: 1000", "  when: gdp < 51 && gini > 0.44\n  weight: 1000", 1)
	card = strings.Replace(card, "text: Bạn trú mưa.", "text: Bạn trú mưa., effects: {money: 1}", 1)
	c := futureSandbox(t, scenario, card, false)
	c.Life.EventChance = 1
	for seed := uint64(1); seed <= 8; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{Year: 2000, Territory: "usa"})
		if err != nil {
			t.Fatal(err)
		}
		var crash, recovery bool
		p := &played{}
		p.live(t, l, 31)
		for _, year := range p.years {
			switch year.Year {
			case 2030:
				// The 2030 row has GDP 67,669 and Gini .418. After the authored
				// shock, the log-normal median for GDP 50,751.75 and Gini .448 is 42,524.18.
				const crashIncome = 42524.18
				if math.Abs(year.Money.YearlyIncome-crashIncome) > 0.01 {
					t.Fatalf("crash income = %.2f, want %.2f", year.Money.YearlyIncome, crashIncome)
				}
				for _, entry := range year.Entries {
					if entry.EventID == "test_storm_card" && math.Abs(entry.MoneyChange-crashIncome) <= 0.01 {
						crash = true
					}
				}
			case 2031:
				recovery = math.Abs(year.Money.YearlyIncome-58969.45) <= 0.01
			}
		}
		if crash && recovery {
			return
		}
	}
	t.Fatal("expected an eligible card paid at the crash median, followed by a recovery to the ordinary median")
}

// A scenario draws its own cards inside its window and Territory only, and its mortality modifier shortens the
// Lives that cross the window.
func TestScenarioBendsTheYearsAndBringsItsCards(t *testing.T) {
	t.Parallel()
	calm := futureSandbox(t, strings.Replace(stormScenario, "MORTALITY", "1", 1), stormCard, true)
	deadly := futureSandbox(t, strings.Replace(stormScenario, "MORTALITY", "5", 1), stormCard, true)

	var seen, outside bool
	var ageCalm, ageDeadly int
	const lives = 60
	for seed := uint64(1); seed <= lives; seed++ {
		b := engine.Birth{Year: 2000, Territory: "usa"}
		l, err := engine.Start(calm, seed, b)
		if err != nil {
			t.Fatal(err)
		}
		for _, y := range live(t, l) {
			for _, e := range y.Entries {
				if e.EventID == "test_storm_card" {
					seen = true
					outside = outside || y.Year < 2030 || y.Year > 2040
				}
			}
		}
		ageCalm += l.Age()
		d, err := engine.Start(deadly, seed, b)
		if err != nil {
			t.Fatal(err)
		}
		live(t, d)
		ageDeadly += d.Age()
	}
	if !seen || outside {
		t.Fatalf("the scenario card must be drawn inside the window and never outside it (seen %v, outside %v)", seen, outside)
	}
	if ageDeadly >= ageCalm {
		t.Fatalf("a mortality of 5 over the window must shorten Lives: mean age %d vs %d over %d Lives", ageDeadly/lives, ageCalm/lives, lives)
	}
	other, err := engine.Start(calm, 1, engine.Birth{Year: 2000, Territory: "india"})
	if err != nil {
		t.Fatal(err)
	}
	live(t, other)
	if got := other.Scenarios(); len(got) != 0 {
		t.Fatalf("a Territory the scenario does not touch lives through none of it: %v", got)
	}

	calm.Investment.Spends = append(calm.Investment.Spends,
		content.Spend{ID: "test_move_to_usa", MoveTo: "usa"},
		content.Spend{ID: "test_move_to_india", MoveTo: "india"},
	)
	birth := engine.Birth{Year: 2029, Territory: "india"}
	migrant, err := engine.Start(calm, 1, birth)
	if err != nil {
		t.Fatal(err)
	}
	log := []string{"invest:2029:spend:test_move_to_usa", "invest:2030:spend:test_move_to_india"}
	if _, err := migrant.Choose(log[0]); err != nil {
		t.Fatal(err)
	}
	if got := migrant.Scenarios(); len(got) != 0 {
		t.Fatalf("the storm is still in the future in 2029: %v", got)
	}
	if _, err := migrant.Choose(log[1]); err != nil {
		t.Fatal(err)
	}
	replayed, err := engine.Replay(calm, 1, birth, log)
	if err != nil {
		t.Fatal(err)
	}
	if got := replayed.Scenarios(); !slices.Equal(got, []string{"test_storm"}) || !slices.Equal(got, migrant.Scenarios()) {
		t.Fatalf("the storm experienced in the USA stays in the replay after returning to India: %v", got)
	}
}

// A Soul at the End of the Three Worlds crosses the Kalpa (the counter goes up, the timeline restarts, the Soul takes
// the Kalpa-crosser Imprint) or Abides (it leaves the Cycle and is closed into the Chronicle); replay is exact.
func TestEndOfTheThreeWorldsTurnsAKalpaOrAbides(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	const seed = 7
	birth := engine.Birth{Year: 2073, Territory: "usa"}

	d := newDriver(t, c, seed, birth)
	d.until(engine.StageEnd)
	if p := d.s.Pending(); p == nil || p.EventID != engine.EndOfWorldsEvent || len(p.Choices) != 2 {
		t.Fatalf("the End scene offers crossing and Abiding: %+v", d.s.Pending())
	}
	d.choose(engine.ChoiceCross)
	for d.s.Stage() == engine.StageImprint || d.s.Stage() == engine.StageKalpa {
		d.choose(d.s.Pending().Choices[0].ID)
	}
	if d.s.Kalpa() != 2 || d.s.Stage() != engine.StageLife || d.s.Life().Origin().Year != c.World.From {
		t.Fatalf("crossing turns the Kalpa and restarts the timeline: Kalpa %d, stage %s, born %d", d.s.Kalpa(), d.s.Stage(), d.s.Life().Origin().Year)
	}
	if !slices.ContainsFunc(d.s.Imprints(), func(h engine.HeldImprint) bool { return h.ID == "kalpa_crosser" }) {
		t.Fatalf("a crossing gives the Kalpa-crosser Imprint: %+v", d.s.Imprints())
	}
	if got, want := d.s.Life().WorldLine(), d.s.WorldLine(); !reflect.DeepEqual(got, want) {
		t.Fatalf("the new Life lives in the Soul's new World Line: %v vs %v", got, want)
	}
	r, err := engine.ReplaySoul(c, seed, birth, d.log)
	if err != nil {
		t.Fatal(err)
	}
	if r.Kalpa() != 2 || r.Life().Origin() != d.s.Life().Origin() || !reflect.DeepEqual(r.Imprints(), d.s.Imprints()) ||
		!reflect.DeepEqual(r.Chronicle(), d.s.Chronicle()) || !reflect.DeepEqual(r.Advance(), d.s.Advance()) {
		t.Fatal("replay must be exact across the Kalpa turn")
	}

	a := newDriver(t, c, seed, birth)
	a.until(engine.StageEnd)
	a.choose(engine.ChoiceAbide)
	chron := a.s.Chronicle()
	if a.s.Stage() != engine.StageAbiding || !a.s.Closed() || chron[len(chron)-1].Ending != engine.EndingAbiding || chron[0].Kalpa != 1 {
		t.Fatalf("Abiding closes the Soul into the Chronicle: stage %s, %+v", a.s.Stage(), chron)
	}
}

// A Life of a later Kalpa that keeps past-life memory can meet an Anomaly of the former Kalpa; one of the first cannot.
func TestFormerKalpaMemoryFeedsAnomalies(t *testing.T) {
	t.Parallel()
	c := futureSandbox(t, strings.Replace(stormScenario, "MORTALITY", "1", 1), "", false)
	met := func(kalpa int) bool {
		for seed := uint64(1); seed <= 60; seed++ {
			l, err := engine.StartWith(c, seed, engine.Birth{Year: 1950, Territory: "usa"}, engine.Mods{Memory: 40, Kalpa: kalpa, WorldSeed: 3})
			if err != nil {
				t.Fatal(err)
			}
			for _, y := range live(t, l) {
				if y.Decision != nil && strings.HasPrefix(y.Decision.EventID, "anomaly_kalpa_") {
					return true
				}
			}
		}
		return false
	}
	if !met(2) || met(1) {
		t.Fatal("an Anomaly of a former Kalpa needs a Soul that crossed one")
	}
}
