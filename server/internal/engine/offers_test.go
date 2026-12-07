package engine_test

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// A Soul that declines every rebirth Offer is asked again on the Realm's schedule and then has the Gate forced on it
// (ADR 0022: the first Offer at year 5, again every 10 years, five declines allowed). A Gate forced this way leaves
// no second-death mark. The Soul holds no Role: a reigning Soul's declines would not count.
func TestRebirthOffersComeAgainThenTheGateIsForced(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	c.Afterlife.Roles = nil
	d := playToJudgment(t, c, roleSeed, roleBirth)
	d.choose(engine.ChoiceContinue)
	var asked []int
	for i := 0; i < 500 && d.s.Stage() == engine.StageAfterlife; i++ {
		if p := d.s.Pending(); p != nil {
			if p.EventID == "offer:rebirth" {
				asked = append(asked, d.s.Afterlife().Year())
			}
			d.choose(d.pick(p)) // the driver declines every Offer
			continue
		}
		d.tick(d.realm().DefaultPursuit().ID, 1)
	}
	if want := []int{5, 15, 25, 35, 45}; !slices.Equal(asked, want) {
		t.Fatalf("rebirth Offers came in Afterlife years %v, want %v", asked, want)
	}
	g := d.s.Gate()
	if d.s.Stage() != engine.StageGate || g == nil || !g.Forced || len(g.Options) != 1 || d.s.Afterlife().Year() != 55 {
		t.Fatalf("the sixth rebirth Offer must force the Gate in year 55, got stage %s, Gate %+v", d.s.Stage(), g)
	}
	d.choose(g.Options[0].ID)
	if slices.ContainsFunc(d.s.Imprints(), func(h engine.HeldImprint) bool { return h.ID == "shattered" }) {
		t.Fatalf("a Gate forced by declined Offers leaves no second-death mark: %+v", d.s.Imprints())
	}
}

// A rank's own Offer sends the Soul on an errand to another Realm with its Role kept, and the way back home is
// offered afterwards (ADR 0022).
func TestErrandOfferKeepsTheRole(t *testing.T) {
	t.Parallel()
	d := intoAfterlife(t, loadSandbox(t))
	d.toRank("clerk")
	d.goal = "errand:blessed" // the clerk is summoned to the Realm of bliss once its merit reaches 60
	d.tickUntil("shadow_wander", func() bool { return d.realm().ID == "blessed" })
	if r := d.s.Afterlife().Role(); r == nil || r.Rank != "clerk" {
		t.Fatalf("an errand keeps the Role: %+v", r)
	}
	d.goal = "return"
	d.tickUntil("blessed_rest", func() bool { return d.realm().ID == "shadow" })
	if r := d.s.Afterlife().Role(); r == nil || r.ID != "underworld_service" {
		t.Fatalf("the Soul comes home with its Role: %+v", r)
	}
}

// The Afterlife Record grades a chosen Gate, and the option taken sets the start of the next Life: its Temperament
// and Gifts (ADR 0022).
func TestGateOptionSetsTheNextLifesStart(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	torment := c.Afterlife.Realm("torment")
	for i := range torment.Gate {
		torment.Gate[i].Temperament, torment.Gate[i].Gifts = "cautious", []string{"stealth"}
	}
	d := playToJudgment(t, c, 2, engine.Birth{Year: 1900, Territory: "vietnam_south"})
	d.choose(engine.ChoiceContinue)
	d.toTorment()
	d.openGate()
	g := d.s.Gate()
	if g == nil || g.Forced || g.Grade != "middle" || len(g.Options) != 2 {
		t.Fatalf("a chosen Gate below merit 60 is middle and offers two options: %+v", g)
	}
	d.choose(g.Options[0].ID)
	for d.s.Stage() == engine.StageImprint || d.s.Stage() == engine.StagePotion {
		d.choose(d.s.Pending().Choices[0].ID)
	}
	id := d.s.Life().Identity()
	if id.Temperament != "cautious" || !slices.Contains(id.Gifts, "stealth") {
		t.Fatalf("the option sets the Temperament and adds the Gift: %+v", id)
	}
}

// A new Soul may start with an Imprint (the Imprint Book, ADR 0022): its first Life is born again carrying it, with
// the Imprint's Temperament and birth Skills, and a replay of the logged entry rebuilds the same Life.
func TestBirthImprintShapesTheFirstLife(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	oath := c.Afterlife.Imprint("oath")
	oath.Temperament = "cautious"
	birth := engine.Birth{Year: 1900, Territory: "uk"}
	plain, err := engine.StartSoul(c, 7, birth)
	if err != nil {
		t.Fatal(err)
	}
	s, err := engine.StartSoul(c, 7, birth)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetBirthImprint("oath"); err != nil {
		t.Fatal(err)
	}
	if got := s.Imprints(); len(got) != 1 || got[0].ID != "oath" || got[0].Left != oath.Lives {
		t.Fatalf("the Soul holds the Imprint for its Lives: %+v", got)
	}
	if s.Life().Origin() != plain.Life().Origin() || s.Life().Identity().Temperament != "cautious" ||
		s.Life().Skills()["scholarship"] != plain.Life().Skills()["scholarship"]+oath.Skills["scholarship"] {
		t.Fatalf("the same birth carries the Imprint's Temperament and Skills: %+v %v", s.Life().Identity(), s.Life().Skills())
	}
	replayed, err := engine.ReplaySoul(c, 7, birth, []string{engine.BirthImprintAction("oath")})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed.Life().Identity(), s.Life().Identity()) || !reflect.DeepEqual(replayed.Life().Skills(), s.Life().Skills()) {
		t.Fatal("the logged starting Imprint replays to the same Life")
	}
	if err := s.SetBirthImprint("shattered"); err == nil {
		t.Fatal("a second starting Imprint, or one that cannot be picked, is refused")
	}
}

// An Imprint the Soul holds opens its own Rebirth Gate option, offered before the Realm's (ADR 0022).
func TestHeldImprintOpensAGateOption(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	torment := c.Afterlife.Realm("torment")
	door := torment.Gate[0]
	door.ID, door.Label = "oath_door", "Một lối riêng của lời thề cũ"
	c.Afterlife.Imprint("oath").GateOptions = []content.GateOption{door}
	birth := engine.Birth{Year: 1900, Territory: "vietnam_south"}
	d := newDriver(t, c, 2, birth)
	if err := d.s.SetBirthImprint("oath"); err != nil {
		t.Fatal(err)
	}
	d.log = append(d.log, engine.BirthImprintAction("oath"))
	d.until(engine.StageJudgment)
	d.choose(engine.ChoiceContinue)
	d.toTorment()
	d.openGate()
	if g := d.s.Gate(); g == nil || len(g.Options) == 0 || g.Options[0].ID != "oath_door" {
		t.Fatalf("the held Imprint's option comes first at the Gate: %+v", g)
	}
}

// An Imprint a Life earns while alive (its `earn` condition, read when the Life ends) is held by the Soul from then
// on, as earned in that Life; it opens its Hidden quest line in the Afterlife, whose answer gives another Imprint at
// the Gate, and a replay of the log rebuilds the same Imprints (ADR 0030).
func TestImprintEarnedInALifeOpensAHiddenQuest(t *testing.T) {
	t.Parallel()
	c := fixtureBundle(t, sandboxFiles(t), os.DirFS("testdata/fixture"), os.DirFS("testdata/sample-afterlife"), os.DirFS("testdata/fixture-imprints"))
	birth := engine.Birth{Year: 1900, Territory: "vietnam_south"}
	d := newDriver(t, c, 2, birth)
	d.until(engine.StageJudgment)
	if got := d.s.Imprints(); len(got) != 1 || got[0].ID != "fx_lived" || !got[0].Earned || got[0].Life != 1 || got[0].Left != 2 {
		t.Fatalf("the ended Life earned the Imprint, held from now on: %+v", got)
	}
	d.choose(engine.ChoiceContinue)
	quest := false
	for i := 0; i < 50 && !quest && d.s.Stage() == engine.StageAfterlife; i++ {
		if p := d.s.Pending(); p != nil && p.EventID == "quest:fx_vigil:watch" {
			quest = true
		}
		d.tick(d.realm().DefaultPursuit().ID, 1)
	}
	if !quest || !slices.Contains(d.s.MetLines(), content.LineKey("fx_lived", "fx_vigil")) {
		t.Fatalf("the held Imprint's Hidden quest came and is remembered as opened: %v", d.s.MetLines())
	}
	d.openGate()
	d.choose(d.s.Gate().Options[0].ID)
	d.until(engine.StageLife)
	ids := func(s *engine.Soul) []string {
		var out []string
		for _, h := range s.Imprints() {
			out = append(out, h.ID)
		}
		return out
	}
	if got := ids(d.s); !slices.Contains(got, "fx_lived") || !slices.Contains(got, "fx_vow") {
		t.Fatalf("the quest's reward came with the Gate: %v", got)
	}
	replayed, err := engine.ReplaySoul(c, 2, birth, d.log)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed.Imprints(), d.s.Imprints()) {
		t.Fatalf("a replay rebuilds the same Imprints: %+v vs %+v", replayed.Imprints(), d.s.Imprints())
	}
}

// A height reached once is kept after the Life falls from it (ADR 0033): a Life put at the top rank of the army at
// 20 and dismissed at 21 still earns, when it ends, the Imprint whose `earn` reads `summit.army_service`.
func TestSummitOutlastsTheFall(t *testing.T) {
	t.Parallel()
	c := fixtureBundle(t, sandboxFiles(t), os.DirFS("testdata/fixture"), os.DirFS("testdata/sample-afterlife"), os.DirFS("testdata/fixture-summit"))
	birth := engine.Birth{Year: 1990, Territory: "vietnam_south"}
	held := func(s *engine.Soul) bool {
		return slices.ContainsFunc(s.Imprints(), func(h engine.HeldImprint) bool { return h.ID == "fx_summit" })
	}
	toJudgment := func(seed uint64) *engine.Soul {
		s, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 2000 && s.Stage() == engine.StageLife; i++ {
			if p := s.Pending(); p != nil {
				if _, err := s.Choose(p.Choices[0].ID); err != nil {
					t.Fatal(err)
				}
				continue
			}
			s.Advance()
		}
		return s
	}
	seed, ok := seedsearch.First(1, 200, func(seed uint64) bool { return toJudgment(seed).Life().Age() >= 22 })
	if !ok {
		t.Fatal("no Life in the seed range lived past 21")
	}
	if s := toJudgment(seed); !held(s) {
		t.Fatalf("seed %d: the Life that once led the army did not earn fx_summit: %+v", seed, s.Imprints())
	}
}

// The pension follows the work that paid social insurance (ADR 0034): a Life of the North put to teaching at 20 (an
// insured Occupation) that retires with 20 insured years or more draws a pension, counted one year a year; a Life of
// the South put to farming rice (informal) that retires without an insured year draws none, and the retirement line
// says why.
func TestPensionFollowsInsuredWork(t *testing.T) {
	t.Parallel()
	c := fixtureBundle(t, sandboxFiles(t), os.DirFS("testdata/fixture"), os.DirFS("testdata/sample-afterlife"), os.DirFS("testdata/fixture-pension"))
	at64 := func(seed uint64, territory string) (*engine.Life, []string) {
		l, err := engine.Start(c, seed, engine.Birth{Year: 1960, Territory: territory})
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for i := 0; i < 3000 && l.Status() != engine.Dead && l.Age() < 64; i++ {
			if p := l.Pending(); p != nil {
				es, err := l.Choose(p.Choices[0].ID)
				if err != nil {
					t.Fatal(err)
				}
				for _, e := range es {
					lines = append(lines, e.Text)
				}
				continue
			}
			for _, y := range l.Advance() {
				for _, e := range y.Entries {
					lines = append(lines, e.Text)
				}
			}
		}
		return l, lines
	}
	retired := func(territory string, insured func(int) bool) func(uint64) bool {
		return func(seed uint64) bool {
			l, _ := at64(seed, territory)
			return l.Status() != engine.Dead && l.Age() >= 64 && l.Work().Retired && insured(l.Work().InsuredYears)
		}
	}
	own := func(l *engine.Life) float64 { m := l.Money(); return m.YearlyIncome - m.PartnerIncome }
	seed, ok := seedsearch.First(1, 400, retired("vietnam_north", func(n int) bool { return n >= 20 }))
	if !ok {
		t.Fatal("no Life in the seed range retired with 20 insured years")
	}
	if l, _ := at64(seed, "vietnam_north"); own(l) <= 0 || l.Work().InsuredYears > l.Age()-17 {
		t.Fatalf("seed %d: 20 insured years give a pension, one a year at most: %d years at %d, own income %v", seed, l.Work().InsuredYears, l.Age(), own(l))
	}
	// Advance may run past 64 to the next card: keep a Life still short of the social pension age (75 in Vietnam
	// from 2021, ADR 0034), which pays the uninsured too.
	young := func(seed uint64) bool { l, _ := at64(seed, "vietnam_south"); return l.Age() < 75 }
	seed, ok = seedsearch.First(1, 400, func(seed uint64) bool {
		return retired("vietnam_south", func(n int) bool { return n == 0 })(seed) && young(seed)
	})
	if !ok {
		t.Fatal("no Life in the seed range retired without social insurance")
	}
	l, lines := at64(seed, "vietnam_south")
	if own(l) != 0 {
		t.Fatalf("seed %d: no insured year, no pension before the social age: own income %v", seed, own(l))
	}
	if !slices.ContainsFunc(lines, func(s string) bool { return strings.Contains(s, "không có lương hưu") }) {
		t.Fatalf("seed %d: the retirement says there is no pension: %q", seed, lines)
	}
}
