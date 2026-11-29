package engine_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// driver plays a Soul through the public API only, answering every decision by one fixed policy:
// the first option, except that deliberate atheism is never confirmed (unless atheism is set). The atheism and
// Conversion cards are known by the end of their ids, so the fixture copies (fx_…) count as well.
type driver struct {
	t        *testing.T
	c        *content.Bundle
	s        *engine.Soul
	log      []string
	segs     []chainSegment // what each Advance returned, with the decision that ended the stretch
	action   string         // a Pursuit change made before the next Advance
	seen     map[engine.Stage]bool
	atheism  bool
	confirms int    // how many times the atheism card was confirmed
	convert  bool   // accept a Conversion card even after atheism was confirmed
	after    int    // Conversion cards accepted after atheism was confirmed
	reborn   bool   // accept the rebirth Offer (otherwise every Offer is declined)
	goal     string // accept an Offer that leads to this Realm (or "abide": the Offer to Abide)
}

func newDriver(t *testing.T, c *content.Bundle, seed uint64, b engine.Birth) *driver {
	t.Helper()
	s, err := engine.StartSoul(c, seed, b)
	if err != nil {
		t.Fatal(err)
	}
	return &driver{t: t, c: c, s: s}
}

func (d *driver) pick(p *engine.Decision) string {
	switch {
	case strings.HasSuffix(p.EventID, "atheism_doubt") && !d.atheism:
		return "hold"
	case strings.HasSuffix(p.EventID, "atheism_doubt"):
		return "ponder"
	case strings.HasSuffix(p.EventID, "atheism_confirm") && !d.atheism:
		return "retreat"
	case strings.HasSuffix(p.EventID, "atheism_confirm"):
		d.confirms++
		return "confirm"
	case strings.HasPrefix(p.EventID, "offer:"):
		key := strings.TrimPrefix(p.EventID, "offer:")
		if key == "rebirth" && d.reborn || d.goal != "" && (key == d.goal || strings.HasSuffix(key, ":"+d.goal)) {
			return engine.OfferAccept
		}
		return engine.OfferDecline
	case strings.HasPrefix(strings.TrimPrefix(p.EventID, "fx_"), "conversion_") && d.confirms > 0:
		if d.convert {
			d.after++
			return p.Choices[0].ID
		}
		return "decline"
	}
	return p.Choices[0].ID
}

func (d *driver) choose(id string) []engine.Entry {
	d.t.Helper()
	e, err := d.s.Choose(id)
	if err != nil {
		d.t.Fatalf("choose %q in stage %s: %v", id, d.s.Stage(), err)
	}
	d.log = append(d.log, id)
	return e
}

// pursuit changes the Pursuit as the client would; an action refused because the Soul moved on while
// the years up to `year` were simulated is not logged, as the server would not log it.
func (d *driver) pursuit(year int, main, second string) {
	d.t.Helper()
	stage := d.s.Stage()
	var realm string
	if stage == engine.StageAfterlife {
		realm = d.realm().ID
	}
	if err := d.s.SetPursuit(year, main, second); err != nil {
		// A Sentence or an accepted Offer may have moved the Soul while the years up to `year` ran.
		if d.s.Stage() == stage && (stage != engine.StageAfterlife || d.realm().ID == realm) {
			d.t.Fatalf("SetPursuit(%d, %s): %v", year, main, err)
		}
		return
	}
	d.log = append(d.log, engine.PursuitAction(year, main, second))
}

// step advances once and answers the decision it stops at (an Afterlife stretch may stop without one).
// It reports whether that Advance brought the Soul into stage `until`; the decision is then left open.
func (d *driver) step(until engine.Stage) bool {
	d.t.Helper()
	stage := d.s.Stage()
	seg := chainSegment{Stage: string(stage), Years: d.s.Advance(), Action: d.action}
	d.action = ""
	if d.seen == nil {
		d.seen = map[engine.Stage]bool{}
	}
	d.seen[stage], d.seen[d.s.Stage()] = true, true
	reached := d.s.Stage() == until
	if !reached {
		if p := d.s.Pending(); p != nil {
			seg.Choice = d.pick(p)
			seg.Result = d.choose(seg.Choice)
		} else if d.s.Closed() {
			// The Soul left the Cycle (Abiding or Dissolution): nothing more to play. A seed search reads the
			// chain as not matching (goldenChainShows wants a second Life) instead of failing the test.
			reached = true
		} else if stage != engine.StageAfterlife {
			d.t.Fatalf("stopped in stage %s without a decision", d.s.Stage())
		}
	}
	d.segs = append(d.segs, seg)
	return reached
}

// until runs the Soul on, answering every decision, until it is in the given stage.
func (d *driver) until(stage engine.Stage) {
	d.t.Helper()
	for i := 0; i < 10000 && d.s.Stage() != stage && !d.s.Closed(); i++ {
		d.step(stage)
	}
	if d.s.Stage() != stage && !d.s.Closed() { // a closed Soul is a non-matching chain for the seed search
		d.t.Fatalf("never reached stage %s", stage)
	}
}

// tick plays up to n Afterlife years in the main Pursuit and answers the cards on the way.
func (d *driver) tick(main string, n int) {
	d.t.Helper()
	for i := 0; i < n && d.s.Stage() == engine.StageAfterlife; i++ {
		if p := d.s.Pending(); p != nil {
			d.choose(d.pick(p))
			continue
		}
		d.pursuit(d.s.Afterlife().Year()+1, main, "")
	}
}

func (d *driver) realm() *content.Realm { return d.s.Afterlife().Realm() }

// steer is the sandbox Pursuit that moves the Soul from one Realm toward another (by a Sentence or an Offer).
var steer = map[string]string{
	"blessed>shadow": "blessed_stray", "shadow>torment": "shadow_sink",
	"shadow>blessed": "shadow_wander", "torment>shadow": "torment_endure",
}

// hop plays the Soul in the sandbox Pursuit that leads from its Realm to `to` until a Sentence takes it there or it
// accepts the Offer that does, declining every other Offer on the way.
func (d *driver) hop(to string) {
	d.t.Helper()
	from := d.realm().ID
	main, ok := steer[from+">"+to]
	if !ok {
		d.t.Fatalf("no way leads from %s to %s", from, to)
	}
	d.goal = to
	defer func() { d.goal = "" }()
	for n := 0; n < 200 && d.s.Stage() == engine.StageAfterlife && d.realm().ID == from; n++ {
		d.tick(main, 1)
	}
	if d.s.Stage() == engine.StageAfterlife && d.realm().ID != to {
		d.t.Fatalf("still in %s after travelling to %s", d.realm().ID, to)
	}
}

// openGate accepts the next rebirth Offer and plays on to the Rebirth Gate, answering cards on the way.
func (d *driver) openGate() {
	d.t.Helper()
	d.reborn = true
	defer func() { d.reborn = false }()
	d.until(engine.StageGate)
}

// toTorment walks the Soul down to the Realm that drains it.
func (d *driver) toTorment() {
	d.t.Helper()
	for d.realm().ID != "torment" {
		d.hop(map[string]string{"blessed": "shadow", "shadow": "torment"}[d.realm().ID])
	}
}

// dieAgain lets the Soul in the Realm of torment waste away until its second death.
func (d *driver) dieAgain() {
	d.t.Helper()
	for d.s.Stage() == engine.StageAfterlife {
		d.tick(d.realm().DefaultPursuit().ID, 1)
	}
	if d.s.Stage() != engine.StageGate {
		d.t.Fatalf("expected the forced Gate after the second death, got stage %s", d.s.Stage())
	}
}

// toBlessedWithMerit walks the Soul to the Realm of bliss and builds up the merit that earns the
// better rebirth options.
func (d *driver) toBlessedWithMerit(merit int) {
	d.t.Helper()
	for r := d.realm().ID; r != "blessed" || d.s.Afterlife().Stats()["merit"] < merit; r = d.realm().ID {
		a := d.s.Afterlife()
		switch r {
		case "blessed":
			d.tick("blessed_teach", 1)
		case "shadow":
			if a.Stats()["merit"] >= 50 {
				d.hop("blessed")
			} else {
				d.tick("shadow_wander", 1)
			}
		case "torment":
			if a.Stats()["merit"] >= 50 {
				d.hop("shadow")
			} else {
				d.tick("torment_endure", 1)
			}
		}
		if d.s.Stage() != engine.StageAfterlife {
			d.t.Fatalf("the Soul left the Afterlife (stage %s) on its way to bliss", d.s.Stage())
		}
	}
}

func playToJudgment(t *testing.T, c *content.Bundle, seed uint64, b engine.Birth) *driver {
	d := newDriver(t, c, seed, b)
	d.until(engine.StageJudgment)
	return d
}

func TestDeathCauseJudgment(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	c.Life.EventChance, c.Life.Debt, c.Occupations = 1, nil, nil
	const born, died = 1900, 1924
	uk := c.World.Territory("uk")
	for year := born; year < died; year++ {
		uk.At(year).Mortality = content.NewMortality(0, 0, 0)
	}
	uk.At(died).Mortality = content.NewMortality(0, 1, 1)
	for _, tc := range []struct {
		cause   string
		outcome content.Outcome
		realm   string
	}{
		{"battle", content.Outcome{Weight: 1, Faith: "other", Branch: "asatru"}, "valhalla"},
		{"tuberculosis", content.Outcome{Weight: 1, Faith: "other", Branch: "asatru"}, "hel"},
		{"homicide", content.Outcome{Weight: 1, Faith: "folk", Deeds: []string{"theft"}}, "wrongly_dead"},
		{"tuberculosis", content.Outcome{Weight: 1, Faith: "folk", Deeds: []string{"theft"}}, "ten_courts"},
	} {
		t.Run(tc.realm, func(t *testing.T) {
			mix := make([]float64, len(content.DeathCauseIDs))
			mix[slices.Index(content.DeathCauseIDs[:], tc.cause)] = 1
			uk.At(died).CauseMix = mix
			c.Events = []*content.Event{{ID: "judgment_fixture", Weight: 1, Once: true, Outcomes: []content.Outcome{tc.outcome}}}
			d := playToJudgment(t, c, 7, engine.Birth{Year: born, Territory: "uk"})
			firstLife := d.segs[len(d.segs)-1].Years
			last := firstLife[len(firstLife)-1]
			if last.Age != died-born || last.DeathCause != tc.cause {
				t.Fatalf("expected %s death at age %d, got %s at age %d", tc.cause, died-born, last.DeathCause, last.Age)
			}
			if v := d.s.Verdict(); v.Realm != tc.realm {
				t.Fatalf("%s death led to %s, want %s", tc.cause, v.Realm, tc.realm)
			}
		})
	}
}

// Judgment picks the first Realm from the Faith's rules over the Deed log and Devotion; changing only
// the Deed log, or only Devotion, changes the Realm. Only confirmed atheism dissolves a Soul, and a Life
// recorded as "no religion" is judged as folk religion.
func TestJudgmentFollowsFaithDevotionAndDeeds(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	deeds := func(kinds ...string) []engine.Deed {
		var out []engine.Deed
		for _, k := range kinds {
			out = append(out, engine.Deed{Kind: k})
		}
		return out
	}
	cases := []struct {
		name     string
		faith    string
		devotion int
		deeds    []engine.Deed
		want     string
	}{
		{"devout Buddhist with good deeds", "buddhist", 70, deeds("charity", "service"), "blessed"},
		{"same, but Devotion has faded", "buddhist", 20, deeds("charity", "service"), "shadow"},
		{"same, but the Deed log is dark", "buddhist", 70, deeds("charity", "service", "theft", "violence", "fraud", "bribery"), "torment"},
		{"devout believer of another Faith", "christian", 45, nil, "blessed"},
		{"lukewarm believer of another Faith", "christian", 30, nil, "shadow"},
		{"violent believer of another Faith", "muslim", 90, deeds("violence", "fraud", "violence"), "torment"},
		{"no religion is judged as the Territory's default Faith", "none", 45, nil, "blessed"},
	}
	for _, tc := range cases {
		v := engine.Judge(c, "vietnam_south", tc.faith, false, tc.devotion, 60, tc.deeds)
		if v.Dissolution || v.Realm != tc.want || v.Text == "" {
			t.Errorf("%s: got %+v, want Realm %q", tc.name, v, tc.want)
		}
	}
	// "No religion" at birth is the default Faith its Territory declares in world.yml.
	for _, terr := range []string{"vietnam_north", "vietnam_north_central", "vietnam_south_central", "vietnam_south", "china", "india", "usa", "uk", "russia"} {
		if v := engine.Judge(c, terr, "none", false, 45, 60, nil); v.Faith != "folk" || v.Dissolution {
			t.Errorf("no religion in %s must be judged as Folk Faith, got %+v", terr, v)
		}
	}
	t.Run("unaffiliated USA birth records the Judgment Faith", func(t *testing.T) {
		c := loadSample(t)
		birth := engine.Birth{Year: 2000, Territory: "usa"}
		for seed := uint64(1); seed <= 30; seed++ {
			d := newDriver(t, c, seed, birth)
			if d.s.Life().Faith() != "none" {
				continue
			}
			d.until(engine.StageJudgment)
			if d.s.Life().Faith() != "none" {
				continue
			}
			if v := d.s.Verdict(); v.Faith != "folk" || v.Cosmology != "underworld" || v.Dissolution {
				t.Fatalf("unaffiliated birth should reach the Folk Judgment: %+v", v)
			}
			if got := d.s.Chronicle()[0].Faith; got != "folk" {
				t.Fatalf("Chronicle Faith = %q, want folk", got)
			}
			return
		}
		t.Fatal("no unaffiliated Life reached Judgment")
	})
	if v := engine.Judge(c, "vietnam_south", "buddhist", true, 90, 60, deeds("charity", "service")); !v.Dissolution || v.Realm != "" {
		t.Errorf("a confirmed atheist must dissolve, got %+v", v)
	}
	input := deeds("charity", "bribery")
	before := engine.Judge(c, "vietnam_south", "buddhist", false, 55, 60, input)
	c.Afterlife.Cosmology(before.Cosmology).Money = &content.AfterlifeCurrency{FuneralEndowment: 1_000_000_000_000}
	after := engine.Judge(c, "vietnam_south", "buddhist", false, 55, 60, input)
	if *before != *after {
		t.Fatalf("the same Judgment inputs returned a different verdict after the endowment changed: %+v -> %+v", before, after)
	}
}

func TestFirstLifeReplaysFamiliarSoulEncounter(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	c.Afterlife.Cycle.Familiar = content.Familiar{Chance: 1, Age: [2]int{1, 1}}
	c.Events = []*content.Event{c.Event("anomaly_familiar_stranger")}
	birth := engine.Birth{Year: 2000, Territory: "uk"}
	kin := []engine.Kin{{Soul: "other", Territory: "uk", Year: 2000}}
	const seed = 8
	first, err := engine.StartSoul(c, seed, birth)
	if err != nil {
		t.Fatal(err)
	}
	first.SetKin(kin)
	replayed, err := engine.ReplaySoul(c, seed, birth, []string{engine.BirthKinAction(kin)})
	if err != nil {
		t.Fatal(err)
	}
	first.Advance()
	replayed.Advance()
	for _, soul := range []*engine.Soul{first, replayed} {
		if d := soul.Pending(); d == nil || d.EventID != "anomaly_familiar_stranger" || soul.Lives() != 1 {
			t.Fatalf("the first Life should meet a familiar Soul: %+v", d)
		}
	}
	replayed, err = engine.ReplaySoul(c, seed, birth, []string{
		engine.BirthKinAction(kin), engine.KinUpdateAction(nil),
	})
	if err != nil {
		t.Fatal(err)
	}
	replayed.Advance()
	if d := replayed.Pending(); d != nil && d.EventID == "anomaly_familiar_stranger" {
		t.Fatal("a Soul closed before the first Advance must not produce a familiar encounter")
	}
}

func TestRebirthGateReplaysKinUpdate(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	c.Afterlife.Cycle.Rebirth.Chance = 1
	kin := []engine.Kin{{Soul: "other", Territory: "vietnam_north", Year: 1960, Living: 4}}
	isLineage := func(o engine.GateOption) bool { return o.ID == content.LineageGateID }
	for seed := uint64(1); seed <= 40; seed++ {
		d := newDriver(t, c, seed, cycleBirth)
		d.until(engine.StageJudgment)
		if d.s.Verdict().Dissolution {
			continue
		}
		d.s.SetKin(kin)
		d.log = append(d.log, engine.KinAction(kin))
		d.choose(engine.ChoiceContinue)
		d.toTorment()
		if d.s.Afterlife().Heirs() != 0 {
			continue
		}
		d.log = append(d.log, engine.KinUpdateAction(nil))
		d.openGate()
		if !slices.ContainsFunc(d.s.Gate().Options, isLineage) {
			continue
		}
		replayed, err := engine.ReplaySoul(c, seed, cycleBirth, d.log)
		if err != nil {
			t.Fatal(err)
		}
		replayed.AdvanceToDecision()
		gate := replayed.Gate()
		if gate == nil || gate.Forced || slices.ContainsFunc(gate.Options, isLineage) {
			t.Fatalf("the Gate still offers the closed Soul's lineage: %+v", gate)
		}
		return
	}
	t.Fatal("no sample reached a chosen Gate with only the other Soul's lineage")
}

// A Conversion accepted after a confirmed atheism ends the atheism: the Life is judged by its new Faith. The fixture
// offers the atheism card in youth and a Conversion later in the Life.
func TestConversionAfterAtheismEndsIt(t *testing.T) {
	t.Parallel()
	c := loadSandboxFixture(t)
	converted := func(seed uint64) *driver {
		d := newDriver(t, c, seed, engine.Birth{Year: 1960, Territory: "india"})
		d.atheism, d.convert = true, true
		d.until(engine.StageJudgment)
		if d.confirms > 0 && d.after > 0 && !d.s.Life().Atheist() { // a Conversion took
			return d
		}
		return nil
	}
	seed, ok := seedsearch.First(1, 200, func(seed uint64) bool { return converted(seed) != nil })
	if !ok {
		t.Fatal("no seed confirmed atheism and then converted")
	}
	if converted(seed).s.Verdict().Dissolution {
		t.Fatalf("seed %d: converted after atheism but the Soul dissolved", seed)
	}
}

// Only a confirmed deliberate-atheism choice leads to Dissolution; a Life born with "no religion" ends in
// the Realm of its Territory's folk religion (here the Underworld).
func TestOnlyConfirmedAtheismDissolves(t *testing.T) {
	t.Parallel()
	c := loadSandboxFixture(t)
	dissolved, folk := 0, 0
	for seed := uint64(1); seed <= 60; seed++ {
		for _, atheism := range []bool{false, true} {
			birth := engine.Birth{Year: 2000, Territory: "vietnam_south"}
			d := newDriver(t, c, seed, birth)
			d.atheism = atheism
			noReligion := d.s.Life().Origin().Faith == "none"
			d.until(engine.StageJudgment)
			v := d.s.Verdict()
			if want := d.confirms > 0; v.Dissolution != want {
				t.Fatalf("seed %d atheism=%v: Dissolution=%v but the atheism card was confirmed %d times", seed, atheism, v.Dissolution, d.confirms)
			}
			if v.Dissolution {
				dissolved++
				d.choose(engine.ChoiceContinue)
				if d.s.Stage() != engine.StageDissolved {
					t.Fatalf("seed %d: a dissolved Soul must end, stage %s", seed, d.s.Stage())
				}
				continue
			}
			if noReligion && d.s.Life().Faith() == "none" {
				folk++
				if v.Faith != "folk" || v.Cosmology != "underworld" {
					t.Fatalf("seed %d: no religion must be judged as folk religion in the Underworld, got %+v", seed, v)
				}
			}
		}
	}
	if dissolved == 0 || folk == 0 {
		t.Fatalf("the sample seeds must cover both cases (dissolved %d, no religion %d)", dissolved, folk)
	}
}

// In the Afterlife the Realm's time runs on the same Advance/Choose API, Realm Pursuits change growth and
// the Soul moves between Realms of one Cosmology.
func TestAfterlifeRunsOnTheSameAPI(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	d := playToJudgment(t, c, 2, engine.Birth{Year: 1900, Territory: "vietnam_south"})
	if v := d.s.Verdict(); v.Dissolution || c.Afterlife.Realm(v.Realm) == nil {
		t.Fatalf("the Judgment must pick a Realm: %+v", v)
	}
	d.choose(engine.ChoiceContinue)
	if d.s.Stage() != engine.StageAfterlife {
		t.Fatalf("expected the Afterlife, got %s", d.s.Stage())
	}
	a := d.s.Afterlife()
	start := a.Realm().ID
	cosmo := a.Cosmology().ID
	d.toTorment()
	if got := d.realm(); got.ID != "torment" || got.Cosmology != cosmo || (start != "torment" && start == got.ID) {
		t.Fatalf("travel must lead to another Realm of the same Cosmology, got %s from %s", got.ID, start)
	}

	before := d.s.Afterlife().Stats()["essence"]
	years := d.s.Afterlife().Year()
	d.tick("torment_endure", 3)
	after := d.s.Afterlife().Stats()["essence"]
	if d.s.Afterlife().Year() <= years || after >= before {
		t.Fatalf("Realm time must advance and the Realm's Pursuit must drain Hồn lực: year %d→%d, essence %d→%d",
			years, d.s.Afterlife().Year(), before, after)
	}
}

// A second death never ends the Soul: it forces a Rebirth Gate with exactly one option and a negative Imprint.
func TestSecondDeathForcesRebirth(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	d := playToJudgment(t, c, 2, engine.Birth{Year: 1900, Territory: "vietnam_south"})
	d.choose(engine.ChoiceContinue)
	d.toTorment()
	d.dieAgain()

	g := d.s.Gate()
	if g == nil || !g.Forced || len(g.Options) != 1 {
		t.Fatalf("the second death must force a Gate with one option, got %+v", g)
	}
	if p := d.s.Pending(); len(p.Choices) != 1 {
		t.Fatalf("a forced Gate has nothing to decline: %+v", p.Choices)
	}
	d.choose(g.Options[0].ID)
	if d.s.Stage() != engine.StageLife || d.s.Lives() != 2 {
		t.Fatalf("the Soul must be reborn, got stage %s after %d Lives", d.s.Stage(), d.s.Lives())
	}
	var shattered *engine.HeldImprint
	for _, h := range d.s.Imprints() {
		if h.ID == "shattered" {
			shattered = &h
		}
	}
	if shattered == nil || c.Afterlife.Imprint("shattered").Kind != "negative" || shattered.Left != 3 {
		t.Fatalf("the second death must leave the negative Imprint of a shattered soul: %+v", d.s.Imprints())
	}
	if d.s.Memory() != 0 {
		t.Fatalf("a shattered soul forgets its past lives, memory %d", d.s.Memory())
	}
	if h := d.s.Life().Stats().Health; h > 40 { // 70 at birth, −30 from the Imprint
		t.Fatalf("the Imprint must be carried into the next Life, health %d", h)
	}
}

// A chosen Rebirth Gate offers 2–3 options with costs and may be left; taking one starts the next Life
// inside that option's era and Territories. A better Afterlife earns more options. Imprints are capped at
// three and fade; a fourth asks the player to drop one.
func TestRebirthGateAndImprints(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	d := playToJudgment(t, c, 2, engine.Birth{Year: 1900, Territory: "vietnam_south"})
	d.choose(engine.ChoiceContinue)

	// A chosen Gate without merit: 2 options, each with a cost; it can be left.
	d.toTorment()
	d.openGate()
	g := d.s.Gate()
	if g == nil || g.Forced || len(g.Options) != 2 {
		t.Fatalf("a chosen Gate must offer its two standard options, got %+v", g)
	}
	for _, o := range g.Options {
		if o.Label == "" || o.CostText == "" {
			t.Fatalf("every option states its cost: %+v", o)
		}
	}
	if p := d.s.Pending(); p.Choices[len(p.Choices)-1].ID != engine.ChoiceStay {
		t.Fatalf("a chosen Gate can be left: %+v", p.Choices)
	}
	d.choose(engine.ChoiceStay)
	if d.s.Stage() != engine.StageAfterlife {
		t.Fatalf("leaving the Gate must return to the Realm, got %s", d.s.Stage())
	}

	// Take an option: the next Life is born within its era and Territories; the Realm's mark and
	// the second death's mark are carried.
	d.openGate()
	opt := d.realm().Gate[slices.IndexFunc(d.realm().Gate, func(o content.GateOption) bool { return o.ID == d.s.Gate().Options[1].ID })]
	d.choose(opt.ID)
	o := d.s.Life().Origin()
	if d.s.Stage() != engine.StageLife || o.Year < opt.Years[0] || o.Year > opt.Years[1] || !slices.Contains(opt.Territories, o.Territory) {
		t.Fatalf("the Life must be born inside %+v, got %+v", opt, o)
	}
	if got := d.s.Imprints(); len(got) != 1 || got[0].ID != "scar" || got[0].Left != 2 {
		t.Fatalf("the Realm of torment leaves its scar for two Lives, got %+v", got)
	}

	// Life 2 ends: the scar fades by one Life. The Soul then earns merit in the Realm of bliss and
	// takes the better option, which brings the Imprints to four.
	d.until(engine.StageJudgment)
	if got := d.s.Imprints(); len(got) != 1 || got[0].Left != 1 {
		t.Fatalf("an Imprint fades one Life at a time, got %+v", got)
	}
	d.choose(engine.ChoiceContinue)
	d.toTorment() // another dark Afterlife: a forced Gate and the shattered soul
	d.dieAgain()
	d.choose(d.s.Gate().Options[0].ID)
	if len(d.s.Imprints()) != 2 {
		t.Fatalf("scar renewed and shattered gained, got %+v", d.s.Imprints())
	}
	d.until(engine.StageJudgment)
	d.choose(engine.ChoiceContinue)
	d.toBlessedWithMerit(60)
	d.openGate()
	g = d.s.Gate()
	if g == nil || len(g.Options) != 3 || g.Options[0].ID != "scholar_house" {
		t.Fatalf("a high Afterlife Record must earn a third, better option first: %+v", g)
	}
	held := len(d.s.Imprints()) // scar and shattered, minus what faded
	d.choose("scholar_house")   // the Realm's blessing and the option's oath arrive
	if held+2 <= content.MaxImprints {
		t.Fatalf("this scenario must overflow the cap (held %d)", held)
	}
	if d.s.Stage() != engine.StageImprint {
		t.Fatalf("a fourth Imprint must ask which to drop, got stage %s", d.s.Stage())
	}
	p := d.s.Pending()
	if len(p.Choices) != content.MaxImprints+1 || d.s.Arriving() == "" {
		t.Fatalf("the choice lists the held Imprints and the arriving one: %+v", p.Choices)
	}
	d.choose(p.Choices[0].ID)
	if got := d.s.Imprints(); len(got) > content.MaxImprints || d.s.Stage() == engine.StageImprint && d.s.Arriving() == "" {
		t.Fatalf("never more than %d Imprints, got %+v", content.MaxImprints, got)
	}
	for d.s.Stage() == engine.StageImprint {
		d.choose(d.s.Pending().Choices[0].ID)
	}
	if d.s.Stage() != engine.StageLife || len(d.s.Imprints()) > content.MaxImprints {
		t.Fatalf("the Soul must be reborn holding at most three Imprints, got stage %s, %+v", d.s.Stage(), d.s.Imprints())
	}
}

// segment of the chain: one stretch of play and the decision that ended it.
type chainSegment struct {
	Stage  string         `json:"stage"`
	Years  []engine.Year  `json:"years,omitempty"`
	Action string         `json:"action,omitempty"`
	Choice string         `json:"choice,omitempty"`
	Result []engine.Entry `json:"result,omitempty"`
}

// playChain plays Life → Judgment → Afterlife → Rebirth Gate → the first stretch of the next Life and
// records everything it sees.
func playChain(t *testing.T, c *content.Bundle, seed uint64, b engine.Birth) (*driver, engine.Origin) {
	t.Helper()
	d := newDriver(t, c, seed, b)
	origin := d.s.Life().Origin()
	d.until(engine.StageAfterlife)
	for d.s.Stage() == engine.StageAfterlife && d.s.Afterlife().Year() < 80 && !(d.crossed() && d.promoted()) {
		d.step(engine.StageGate)
	}
	if d.s.Stage() == engine.StageAfterlife { // accept the next rebirth Offer
		d.openGate()
	}
	d.step(engine.StageLife) // the first option of the Gate
	if d.s.Stage() == engine.StagePotion {
		d.step(engine.StageLife) // the first answer to the potion: drink and forget
	}
	d.segs = append(d.segs, chainSegment{Stage: string(d.s.Stage()), Years: d.s.Advance()})
	return d, origin
}

// richTenCourts plays the Soul of seed to the Ten Courts and returns it when its Life left a rich descendant.
func richTenCourts(t *testing.T, c *content.Bundle, seed uint64) *driver {
	t.Helper()
	d := afterlifeOf(t, c, seed)
	if d == nil || d.realm().ID != "ten_courts" || !slices.ContainsFunc(d.s.Afterlife().Living(), func(f engine.Figure) bool {
		return f.Alive && f.Generation > 0 && f.Wealth >= 70
	}) {
		return nil
	}
	return d
}

func goldenAfterlifeMoney(t *testing.T, c *content.Bundle, recorded uint64) map[string]any {
	t.Helper()
	// a seed that reaches the Ten Courts with a rich descendant and whose first guard bribe takes
	seed := goldenSeed(t, recorded, 1, 2000, "afterlife money", func(seed uint64) bool {
		d := richTenCourts(t, c, seed)
		if d == nil {
			return false
		}
		d.pursuit(0, "courts_serve", "")
		d.s.Advance()
		i := slices.IndexFunc(d.s.AfterlifeMoneyOptions(), func(o engine.AfterlifeSpendOption) bool { return o.ID == "bribe_guard" && o.Affordable })
		if i < 0 {
			return false
		}
		bribe, err := d.s.Choose(d.s.AfterlifeMoneyOptions()[i].ChoiceID)
		if err != nil || len(bribe) != 1 || len(bribe[0].Effects) != 1 {
			return false
		}
		// the paid Rebirth Gate option is a chance roll: the seed must also be one where it takes
		d.openGate()
		j := slices.IndexFunc(d.s.AfterlifeMoneyOptions(), func(o engine.AfterlifeSpendOption) bool { return o.ID == "buy_rebirth_gate" && o.Affordable })
		if j < 0 {
			return false
		}
		paid, err := d.s.Choose(d.s.AfterlifeMoneyOptions()[j].ChoiceID)
		return err == nil && len(paid) == 2 && d.s.Stage() == engine.StagePotion
	})
	d := richTenCourts(t, c, seed)
	if d == nil {
		t.Fatalf("seed %d: the Soul must enter the Ten Courts with a rich descendant", seed)
	}
	opening := d.s.AfterlifeMoney().Balance
	d.pursuit(0, "courts_serve", "")
	years := d.s.Advance()
	// A descendant of Wealth 70 or more makes offerings of at least 70 times the Underworld's 10,000,000 per Wealth.
	if len(years) == 0 || years[0].AfterlifeIncome.Offerings < 700_000_000 ||
		years[0].AfterlifeIncome.Role != 100_000_000 || years[0].AfterlifeIncome.Pursuit != 50_000_000 {
		t.Fatalf("the first year must credit the rich descendant, Role and Pursuit: %#v", years)
	}
	quote := func(id string) engine.AfterlifeSpendOption {
		t.Helper()
		options := d.s.AfterlifeMoneyOptions()
		for _, o := range options {
			if o.ID == id && o.Affordable {
				return o
			}
		}
		t.Fatalf("expected an affordable %s quote in %s: %+v", id, d.s.Stage(), options)
		return engine.AfterlifeSpendOption{}
	}
	verdict := *d.s.Verdict()
	beforeBribe := d.s.AfterlifeMoney().Balance
	bribeQuote := quote("bribe_guard")
	bribe := d.choose(bribeQuote.ChoiceID)
	if len(bribe) != 1 || bribe[0].AfterlifeMoneyChange != -100_000_000 ||
		d.s.AfterlifeMoney().Balance != beforeBribe-100_000_000 || len(bribe[0].Effects) != 1 ||
		*d.s.Verdict() != verdict {
		t.Fatalf("the guard bribe must debit the wallet without changing Judgment: %+v", bribe)
	}
	balance := d.s.AfterlifeMoney().Balance
	if _, err := d.s.Choose(bribeQuote.ChoiceID); err == nil || d.s.AfterlifeMoney().Balance != balance {
		t.Fatal("the same quote was accepted twice or charged on rejection")
	}
	deeds := d.s.AfterlifeDeeds()
	if len(deeds) != 1 || deeds[0].Kind != "bribery" || deeds[0].EventID != "bribe_guard" {
		t.Fatalf("expected the guard bribe in the Afterlife Deed log: %+v", deeds)
	}
	d.openGate()
	beforeGate := d.s.AfterlifeMoney().Balance
	paid := d.choose(quote("buy_rebirth_gate").ChoiceID)
	if len(paid) != 2 || paid[0].AfterlifeMoneyChange != -500_000_000 || paid[1].EventID != "gate" ||
		d.s.Stage() != engine.StagePotion {
		t.Fatalf("expected the paid Rebirth Gate option to take the Soul to the potion scene: %s %+v", d.s.Stage(), paid)
	}
	remainder := d.s.AfterlifeMoney().Balance
	if remainder <= 0 || remainder != beforeGate-500_000_000 {
		t.Fatalf("expected a positive remainder after the Gate payment: %d -> %d", beforeGate, remainder)
	}
	replayed, err := engine.ReplaySoul(c, seed, cycleBirth, d.log)
	if err != nil {
		t.Fatal(err)
	}
	if replayed.Stage() != d.s.Stage() || !reflect.DeepEqual(replayed.AfterlifeMoney(), d.s.AfterlifeMoney()) ||
		!reflect.DeepEqual(replayed.AfterlifeDeeds(), deeds) || *replayed.Verdict() != verdict {
		t.Fatal("replay did not reproduce the paid Gate and the bribery Deed")
	}
	d.choose(engine.ChoiceDrink)
	if d.s.Stage() != engine.StageLife {
		t.Fatalf("the paid Rebirth Gate must lead to a new Life, got %s", d.s.Stage())
	}
	if wallet := d.s.AfterlifeMoney(); wallet.CurrencyID != "" || wallet.Balance != 0 {
		t.Fatalf("the new Life carried a balance across rebirth: %+v", wallet)
	}
	replayed, err = engine.ReplaySoul(c, seed, cycleBirth, d.log)
	if err != nil {
		t.Fatal(err)
	}
	if replayed.Stage() != d.s.Stage() || replayed.Life().Origin() != d.s.Life().Origin() ||
		replayed.Life().Money() != d.s.Life().Money() || replayed.AfterlifeMoney().Balance != 0 {
		t.Fatal("replay did not reproduce the next Life")
	}
	return map[string]any{
		"seed": seed, "birth": cycleBirth, "actions": d.log, "opening_balance": opening,
		"first_income": years[0].AfterlifeIncome, "bribe": bribe, "afterlife_deeds": deeds,
		"paid_gate": paid, "remainder": remainder, "rebirth": d.s.Life().Origin(),
	}
}

// goldenRecord holds the seeds the golden file recorded for its sections. The golden replay runs on the shipped
// content on purpose (ADR 0014): a normal run replays these seeds, and `make golden` (-update) searches each section's
// lowest qualifying seed again and rewrites the file, so a content change shows as a reviewed golden diff.
type goldenRecord struct {
	Seed           uint64 `json:"seed"`
	AfterlifeMoney struct {
		Seed uint64 `json:"seed"`
	} `json:"afterlife_money"`
	Employment struct {
		Seed uint64 `json:"seed"`
	} `json:"employment"`
	Investments struct {
		Seed uint64 `json:"seed"`
	} `json:"investments"`
	Migration map[string]struct {
		Seed uint64 `json:"seed"`
	} `json:"migration"`
}

const goldenPath, goldenFingerprintPath = "testdata/golden.json", "testdata/golden.sha256"

// readGoldenRecord reads the seeds of the golden file; with -update it returns none, as every seed is searched again.
func readGoldenRecord(t *testing.T) goldenRecord {
	t.Helper()
	var r goldenRecord
	if *update {
		return r
	}
	raw, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("golden file missing (run make golden): %v", err)
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// goldenSeed is the seed of a golden section: the recorded one, or with -update the lowest seed in [from, to] that
// qualifies.
func goldenSeed(t *testing.T, recorded, from, to uint64, section string, qualifies func(seed uint64) bool) uint64 {
	t.Helper()
	if !*update {
		if recorded == 0 {
			t.Fatalf("the golden file records no seed for %s (run make golden)", section)
		}
		return recorded
	}
	seed, ok := seedsearch.First(from, to, qualifies)
	if !ok {
		t.Fatalf("no seed in %d–%d shows the golden %s", from, to, section)
	}
	return seed
}

// goldenFingerprint is the fingerprint of the golden replay without its content version, which
// TestWorkOutfitReplayProbe compares with testdata/golden.sha256.
func goldenFingerprint(t *testing.T, raw []byte) string {
	t.Helper()
	var replay map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&replay); err != nil {
		t.Fatal(err)
	}
	if _, ok := replay["content_version"].(string); !ok {
		t.Fatal("the golden replay must record its content version")
	}
	delete(replay, "content_version")
	normalized, err := json.Marshal(replay)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(normalized))
}

// goldenChainShows reports whether the Soul walked Life, Judgment, Afterlife and the Gate into a second Life, its Afterlife
// held a Role promotion and a mortal crossing, and its first Life showed household income at 17 and its own at 18.
func goldenChainShows(d *driver) bool {
	if d.s.Lives() != 2 || d.s.Stage() != engine.StageLife {
		return false
	}
	for _, want := range []engine.Stage{engine.StageLife, engine.StageJudgment, engine.StageAfterlife, engine.StageGate} {
		if !d.seen[want] {
			return false
		}
	}
	var childIncome, adultIncome, crossing bool
	for _, s := range d.segs {
		for _, y := range s.Years {
			if s.Stage == string(engine.StageLife) && !y.Died && y.Age > 0 {
				childIncome = childIncome || y.Age == 17 && y.Money.HouseholdIncome && y.Money.IncomeRank > 50
				adultIncome = adultIncome || y.Age == 18 && !y.Money.HouseholdIncome && y.Money.IncomeRank == 50
			}
			crossing = crossing || y.Decision != nil && y.Decision.Scene == engine.SceneCrossing
		}
	}
	return childIncome && adultIncome && crossing && d.promoted()
}

// The whole cycle is reproduced by replaying seed + first birth + action log, and matches the golden file.
func TestGoldenSoulReplay(t *testing.T) {
	c := loadSample(t)
	t.Cleanup(func() {
		if t.Failed() {
			t.Log("if the change is intended, regenerate the golden replay with `make golden` and review its diff")
		}
	})
	recorded := readGoldenRecord(t)
	t.Run("household below subsistence", func(t *testing.T) {
		for seed := uint64(1); seed <= 30; seed++ {
			l, err := engine.Start(c, seed, engine.Birth{Year: 1900, Territory: "uk"})
			if err != nil {
				t.Fatal(err)
			}
			if l.Origin().IncomeFifth != 1 {
				continue
			}
			p := &played{}
			p.live(t, l, 15)
			for _, y := range p.years {
				if !y.Money.BelowSubsistence {
					continue
				}
				for _, e := range y.Entries {
					if e.EventID == "subsistence" && len(e.Effects) == 2 &&
						e.Effects[0] == (engine.Effect{Stat: "health", Delta: -2}) &&
						e.Effects[1] == (engine.Effect{Stat: "happiness", Delta: -2}) {
						return
					}
				}
				t.Fatal("a subsistence shortfall must cost Health and Happiness")
			}
		}
		t.Fatal("no first-fifth household ran short of necessities")
	})
	t.Run("Vietnam 1985 currency reform", func(t *testing.T) {
		l, err := engine.Start(c, 5, engine.Birth{Year: 1984, Territory: "vietnam_north"})
		if err != nil {
			t.Fatal(err)
		}
		worth := l.Money().NetWorth
		for _, year := range l.Advance() {
			if year.Year != 1985 {
				continue
			}
			for _, entry := range year.Entries {
				if conversion := entry.Conversion; conversion != nil {
					if conversion.Rate != 10 || conversion.RealNetWorth != worth ||
						conversion.OldNominal != 10*conversion.NewNominal || entry.MoneyChange != 0 ||
						conversion.To != year.Money.CurrencyID {
						t.Fatalf("incorrect 10:1 conversion: %+v", conversion)
					}
					return
				}
			}
		}
		t.Fatal("the 1985 reform is missing from the Life feed")
	})
	t.Run("Soviet savings deposit quote", func(t *testing.T) {
		for seed := uint64(1); seed <= 32; seed++ {
			l, err := engine.Start(c, seed, engine.Birth{Year: 1922, Territory: "russia"})
			if err != nil {
				t.Fatal(err)
			}
			p := &played{}
			p.live(t, l, 25)
			for _, year := range p.years {
				if year.Year != 1947 {
					continue
				}
				for _, entry := range year.Entries {
					conversion := entry.Conversion
					if conversion == nil || conversion.OldNominal <= 10000 {
						continue
					}
					quote := conversion.SavingsDepositQuote
					if quote == nil || quote.OldNominal != conversion.OldNominal {
						t.Fatalf("the reform should quote the opening savings as a deposit: %+v", conversion)
					}
					// 10,000 old rubles yield 7,666 2/3 new rubles. The remainder converts at 2:1.
					want := 7666.666666666667 + (quote.OldNominal-10000)/2
					if math.Abs(quote.NewNominal-want) > 1e-8 || entry.MoneyChange != 0 {
						t.Fatalf("deposit conversion got %+v, want %.2f new rubles with real Money unchanged", quote, want)
					}
					var cooperative *engine.NominalConversion
					for i := range conversion.HoldingQuotes {
						if conversion.HoldingQuotes[i].Holding == "cooperative_and_collective_farm_deposit" {
							cooperative = &conversion.HoldingQuotes[i]
						}
					}
					if cooperative == nil || cooperative.OldNominal != quote.OldNominal ||
						math.Abs(cooperative.NewNominal-0.8*quote.OldNominal) > 1e-8 ||
						len(cooperative.Bands) != 1 || cooperative.Bands[0].Rate != 1.25 ||
						!strings.Contains(entry.Text, "hợp tác xã và nông trang tập thể") || !strings.Contains(entry.Text, "1,25") {
						t.Fatalf("the 1947 feed must also show the cooperative deposit rate: %+v, text %q", cooperative, entry.Text)
					}
					return
				}
			}
		}
		t.Fatal("no seeded Life reached the reform with savings across all three deposit bands")
	})
	const year = 1900
	birth := engine.Birth{Year: year, Territory: "uk"}
	seed := goldenSeed(t, recorded.Seed, 1, 400, "chain", func(seed uint64) bool {
		d, _ := playChain(t, c, seed, birth)
		return goldenChainShows(d)
	})
	d, origin := playChain(t, c, seed, birth)
	segs, log, soul := d.segs, d.log, d.s
	if got, want := segs[0].Years[0].Stats.Wealth, 20*origin.IncomeFifth-10; got != want {
		t.Fatalf("birth Wealth = %d, want the midpoint of the birth income fifth (%d)", got, want)
	}

	if soul.Lives() != 2 || soul.Stage() != engine.StageLife {
		t.Fatalf("the chain must end in the second Life, got stage %s after %d Lives", soul.Stage(), soul.Lives())
	}
	for _, want := range []engine.Stage{engine.StageLife, engine.StageJudgment, engine.StageAfterlife, engine.StageGate} {
		if !d.seen[want] {
			t.Fatalf("the chain skipped the %s stage: %v", want, d.seen)
		}
	}

	var promoted, crossing bool // the chain must hold a Role promotion and a mortal crossing
	var childIncome, adultIncome bool
	for _, s := range segs {
		for _, y := range s.Years {
			if s.Stage == string(engine.StageLife) && math.Abs(y.Money.NetWorth-(y.Money.Savings-y.Money.Debt)) > 1e-8 {
				t.Fatalf("Life Year %d has an unrecorded liability: %+v", y.Year, y.Money)
			}
			if s.Stage == string(engine.StageLife) && !y.Died && y.Age > 0 {
				if y.Money.YearlyIncome <= 0 || y.Money.Budget.Food <= 0 || y.Money.Savings < 0 {
					t.Fatalf("Life Year %d has no usable annual budget: %+v", y.Year, y.Money)
				}
				childIncome = childIncome || y.Age == 17 && y.Money.HouseholdIncome && y.Money.IncomeRank > 50
				adultIncome = adultIncome || y.Age == 18 && !y.Money.HouseholdIncome && y.Money.IncomeRank == 50
			}
			for _, e := range y.Entries {
				promoted = promoted || e.EventID == "rank_up"
			}
			crossing = crossing || y.Decision != nil && y.Decision.Scene == engine.SceneCrossing
		}
	}
	if !childIncome || !adultIncome {
		t.Fatalf("golden Life must show household income at 17 (%v) and median income at 18 (%v)", childIncome, adultIncome)
	}
	if !promoted || !crossing {
		t.Fatalf("the golden Afterlife must hold a Role promotion (%v) and a mortal crossing (%v)", promoted, crossing)
	}

	// Replaying the log rebuilds the Soul exactly where the first run stopped.
	r, err := engine.ReplaySoul(c, seed, engine.Birth{Year: origin.Year, Territory: origin.Territory}, log)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := r.Advance(), segs[len(segs)-1].Years; !reflect.DeepEqual(got, want) {
		t.Fatalf("replay differs from the original run")
	}
	if !reflect.DeepEqual(r.Imprints(), soul.Imprints()) || r.Life().Origin() != soul.Life().Origin() {
		t.Fatalf("replay must carry the same Imprints and be reborn in the same place")
	}

	moneyChain := goldenAfterlifeMoney(t, c, recorded.AfterlifeMoney.Seed)
	// The investment log also replays against the shipped catalogue (without the schooling arc) without test-only events.
	shipped := loadPinned(t)
	investments := goldenMortalInvestments(t, shipped, recorded.Investments.Seed)
	migration := goldenMigration(t, shipped, recorded)
	employment := playEmployment(t, c, goldenSeed(t, recorded.Employment.Seed, 1, 400, "employment", func(seed uint64) bool {
		_, why := employmentHistory(t, c, seed)
		return why == ""
	}))
	got, err := json.MarshalIndent(map[string]any{
		"seed": seed, "birth_year": year, "origin": origin, "content_version": c.Version,
		"actions": log, "imprints": soul.Imprints(), "segments": segs, "afterlife_money": moneyChain,
		"employment": employment, "investments": investments, "migration": migration,
	}, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	path := goldenPath
	if *update {
		if err := os.WriteFile(path, append(got, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(goldenFingerprintPath, []byte(goldenFingerprint(t, got)+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("golden file missing (run with -update): %v", err)
	}
	if strings.ReplaceAll(string(want), "\r\n", "\n") != string(append(got, '\n')) {
		t.Fatalf("chain differs from golden %s; if the change is intended, rerun with -update", path)
	}
}

// promoted reports whether the Soul has climbed a rank of its Role so far.
func (d *driver) promoted() bool {
	for _, s := range d.segs {
		for _, y := range s.Years {
			for _, e := range y.Entries {
				if e.EventID == "rank_up" {
					return true
				}
			}
		}
	}
	return false
}

// crossed reports whether the Soul has played a quest through its mortal-world crossing.
func (d *driver) crossed() bool {
	for _, q := range d.s.Afterlife().Quests() {
		if len(q.Played) >= 2 {
			return true
		}
	}
	return false
}

// Christian Judgment differs by denomination, as designed (docs/game-design.md, Realms of the first Cosmologies):
// Catholics end in Purgatory unless saintly or unrepentant, the Orthodox go through the aerial toll-houses,
// Protestants go straight to Heaven or Hell, and a child who died unbaptized goes to Limbo whatever the
// denomination. The denomination of a Life comes from its Territory's shares (world.yml): Vietnam is mostly
// Catholic, the USA Protestant, Russia Orthodox.
func TestChristianJudgmentDiffersByDenomination(t *testing.T) {
	t.Parallel()
	c, err := content.Load(shippedFS())
	if err != nil {
		t.Fatal(err)
	}
	deeds := func(kinds ...string) []engine.Deed {
		var out []engine.Deed
		for _, k := range kinds {
			out = append(out, engine.Deed{Kind: k})
		}
		return out
	}
	const catholic, orthodox, protestant = "vietnam_south", "russia", "usa"
	cases := []struct {
		name                           string
		devotion, age                  int
		deeds                          []engine.Deed
		catholic, orthodox, protestant string
	}{
		{"a believer with some theft, confessed", 55, 50, deeds("theft", "theft", "charity", "charity"), "purgatory", "toll_houses", "paradise"},
		{"a saint", 90, 60, deeds("charity", "charity", "service", "devotion"), "paradise", "paradise", "paradise"},
		{"an unrepentant killer", 10, 40, deeds("violence", "violence", "violence", "violence"), "circle_7", "circle_5", "circle_7"},
		{"a lukewarm Life with no deeds", 20, 40, nil, "purgatory", "toll_houses", "paradise"},
		{"an unbaptized child", 0, 3, nil, "limbo", "limbo", "limbo"},
		{"a baptized child", 0, 3, deeds("baptism"), "paradise", "paradise", "paradise"},
	}
	for _, tc := range cases {
		for terr, want := range map[string]string{catholic: tc.catholic, orthodox: tc.orthodox, protestant: tc.protestant} {
			if v := engine.Judge(c, terr, "christian", false, tc.devotion, tc.age, tc.deeds); v.Realm != want || v.Cosmology != "christianity" || v.Text == "" {
				t.Errorf("%s in %s: got %+v, want Realm %q of christianity", tc.name, terr, v, want)
			}
		}
	}

	// Purgatory is for Catholics only, the toll-houses for the Orthodox only, over a grid of Lives.
	for terr, forbidden := range map[string][]string{catholic: {"toll_houses"}, orthodox: {"purgatory"}, protestant: {"purgatory", "toll_houses"}} {
		for _, devotion := range []int{0, 20, 40, 60, 80, 100} {
			for _, ds := range [][]engine.Deed{nil, deeds("theft", "bribery", "fraud"), deeds("violence", "violence", "violence", "violence", "fraud"), deeds("charity", "service", "devotion", "charity")} {
				if v := engine.Judge(c, terr, "christian", false, devotion, 45, ds); slices.Contains(forbidden, v.Realm) {
					t.Errorf("a Life in %s with Devotion %d was judged to %s", terr, devotion, v.Realm)
				}
			}
		}
	}

	// The denomination of a born Life follows the Territory's shares: the USA has Catholics and Protestants,
	// and a Life in Russia is mostly Orthodox.
	count := func(terr string) map[string]int {
		n := map[string]int{}
		for seed := uint64(1); seed <= 400; seed++ {
			l, err := engine.Start(c, seed, engine.Birth{Year: 1900, Territory: terr})
			if err != nil {
				t.Fatal(err)
			}
			if l.Faith() == "christian" {
				n[l.Branch()]++
			}
		}
		return n
	}
	if n := count("usa"); n["protestant"] <= n["catholic"] || n["catholic"] == 0 {
		t.Errorf("Christians born in the USA by denomination: %v, want mostly Protestant with some Catholics", n)
	}
	if n := count("russia"); n["orthodox"] < 5*(n["catholic"]+n["protestant"]) || n["orthodox"] == 0 {
		t.Errorf("Christians born in Russia by denomination: %v, want mostly Orthodox", n)
	}
}
