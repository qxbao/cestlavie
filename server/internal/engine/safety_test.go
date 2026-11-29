package engine_test

import (
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// playSoul runs a Soul's first Life to its end, answering each card with pick, and returns every ledger line of the
// Life, the action log and the Soul. gentle is the "Bớt cảnh nặng" setting the Soul starts with.
func playSoul(t *testing.T, c *content.Bundle, seed uint64, b engine.Birth, gentle bool, pick func(*engine.Decision) string) ([]engine.Entry, []string, *engine.Soul) {
	t.Helper()
	sl, err := engine.StartSoul(c, seed, b)
	if err != nil {
		t.Fatal(err)
	}
	var log []string
	if gentle {
		sl.SetGentle(true)
		log = append(log, engine.BirthGentleAction(true))
	}
	var lines []engine.Entry
	for range 500 {
		for _, y := range sl.Advance() {
			lines = append(lines, y.Entries...)
		}
		if sl.Stage() != engine.StageLife {
			return lines, log, sl
		}
		d := sl.Pending()
		if d == nil {
			t.Fatal("the Life stopped without a card or a death")
		}
		choice := pick(d)
		out, err := sl.Choose(choice)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, out...)
		log = append(log, choice)
	}
	t.Fatal("the Life did not end")
	return nil, nil, nil
}

// Assisted dying is a choice, offered only where the law allows it: an adult in a late illness arc in a lawful place
// chooses it, the Life ends with the cause assisted_dying, the Deed is recorded for Judgment, and the whole Soul
// replays from its log. A place with no law never offers it.
func TestAssistedDyingEndsALifeWhereTheLawAllows(t *testing.T) {
	t.Parallel()
	pick := func(d *engine.Decision) string {
		if d.EventID == "assisted_dying_offer" {
			return "assisted"
		}
		return d.Choices[0].ID
	}
	setup := func(territory string, share float64) *content.Bundle {
		c := loadSample(t)
		for year := 1850; year <= 2075; year++ { // every death is a long illness, so an arc starts early
			mix := make([]float64, len(content.DeathCauseIDs))
			mix[slices.Index(content.DeathCauseIDs[:], "cancer")] = 1
			c.World.Territory(territory).At(year).CauseMix = mix
		}
		c.Life.AssistedDying.Laws = []content.AssistedLaw{{Territory: "usa", FromYear: 1900, Share: share}}
		return c
	}
	offered := func(lines []engine.Entry) bool {
		return slices.ContainsFunc(lines, func(e engine.Entry) bool { return e.EventID == "assisted_dying_offer" })
	}

	c := setup("usa", 1)
	var found bool
	for seed := uint64(1); seed <= 60 && !found; seed++ {
		b := engine.Birth{Year: 1940, Territory: "usa"}
		lines, log, sl := playSoul(t, c, seed, b, false, pick)
		if !slices.Contains(log, "assisted") {
			continue
		}
		found = true
		l := sl.Life()
		if l.Status() != engine.Dead || sl.Stage() != engine.StageJudgment {
			t.Fatalf("a Life that chose assisted dying must be dead and at Judgment, got %s at %s", l.Status(), sl.Stage())
		}
		if !slices.ContainsFunc(l.Deeds(), func(d engine.Deed) bool { return d.Kind == "assisted_dying" }) {
			t.Fatalf("the Deed was not recorded: %+v", l.Deeds())
		}
		if l.Age() < 18 {
			t.Fatalf("assisted dying at %d", l.Age())
		}
		// The death year reached the client like any death: its line names the cause, in plain words.
		if last := lines[len(lines)-1]; last.EventID != "death" || l.DeathLine() != last.Text || !strings.Contains(last.Text, c.Life.DeathCauses["assisted_dying"]) {
			t.Fatalf("the Life's last line is %+v, want the death line %q", last, l.DeathLine())
		}
		replayed, err := engine.ReplaySoul(c, seed, b, log)
		if err != nil {
			t.Fatal(err)
		}
		if got := replayed.Life(); got.Status() != engine.Dead || got.Age() != l.Age() || replayed.Stage() != engine.StageJudgment {
			t.Fatalf("the replay differs: %s at age %d (%s), want dead at %d", got.Status(), got.Age(), replayed.Stage(), l.Age())
		}
	}
	if !found {
		t.Fatal("no Life in 60 seeds was offered and took assisted dying")
	}

	none := setup("usa", 0)
	for seed := uint64(1); seed <= 20; seed++ {
		if lines, _, _ := playSoul(t, none, seed, engine.Birth{Year: 1940, Territory: "usa"}, false, pick); offered(lines) {
			t.Fatalf("seed %d: assisted dying was offered where no law allows it", seed)
		}
	}
}

// "Bớt cảnh nặng" removes every heavy-tagged card and Moment, deterministically: with the setting on no heavy line
// appears across many seeds (and with it off they do), and a Soul that started with it replays to the same Life.
func TestGentleSettingRemovesHeavyScenes(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	for i, m := range c.Moments { // stand-ins: tag enough everyday cards that a Life meets them
		if i%3 == 0 {
			m.Heavy = []string{"violence"}
		}
	}
	for i, e := range c.Events {
		if len(e.Realms) == 0 && i%7 == 0 {
			e.Heavy = []string{"abuse"}
		}
	}
	first := func(d *engine.Decision) string { return d.Choices[0].ID }
	heavy := func(lines []engine.Entry) int {
		n := 0
		for _, e := range lines {
			// The death line carries the tags of its cause (safety.yml death_heavy) so the help-line box shows
			// beside it; a death is not a scene the setting can leave out, so it is not counted.
			if len(e.Heavy) > 0 && e.EventID != "death" {
				n++
			}
		}
		return n
	}
	var withoutSetting, withSetting int
	for seed := uint64(1); seed <= 12; seed++ {
		b := engine.Birth{Year: 1960, Territory: "uk"}
		lines, _, _ := playSoul(t, c, seed, b, false, first)
		withoutSetting += heavy(lines)
		lines, log, sl := playSoul(t, c, seed, b, true, first)
		withSetting += heavy(lines)
		if seed != 3 {
			continue
		}
		replayed, err := engine.ReplaySoul(c, seed, b, log)
		if err != nil {
			t.Fatal(err)
		}
		replayed.AdvanceToDecision()
		if got, want := replayed.Life(), sl.Life(); got.Status() != want.Status() || got.Age() != want.Age() || got.Stats() != want.Stats() {
			t.Fatalf("the replay of a gentle Soul differs: age %d stats %+v, want age %d stats %+v", got.Age(), got.Stats(), want.Age(), want.Stats())
		}
	}
	if withoutSetting == 0 {
		t.Fatal("the control run met no heavy line, so the test proves nothing")
	}
	if withSetting != 0 {
		t.Fatalf("%d heavy lines appeared with the setting on", withSetting)
	}
}
