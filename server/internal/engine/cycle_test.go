package engine_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

var cycleBirth = engine.Birth{Year: 1900, Territory: "vietnam_south"}

// afterlifeOf plays a fresh Soul through its Life and Judgment into the Afterlife (nil if it dissolved).
func afterlifeOf(t *testing.T, c *content.Bundle, seed uint64) *driver {
	t.Helper()
	d := newDriver(t, c, seed, cycleBirth)
	for d.s.Stage() == engine.StageLife && d.s.Life().Age() < 22 { // grow up, then take a family: a spouse, then children
		d.step(engine.StageJudgment)
	}
	if d.s.Stage() == engine.StageLife {
		d.pursuit(d.s.Life().Year(), "family", "")
	}
	d.until(engine.StageJudgment)
	if d.s.Verdict().Dissolution {
		return nil
	}
	d.choose(engine.ChoiceContinue)
	return d
}

// idle plays n Afterlife years in the Realm's default Pursuit.
func (d *driver) idle(n int) {
	d.t.Helper()
	d.tick(d.realm().DefaultPursuit().ID, n)
}

// The descendants of an ended Life keep living in the background: they have children and die while the
// Afterlife runs, their offerings pile up as Veneration, and a Life that left nobody behind starves.
func TestDescendantsFeedVenerationAndNoLineageStarves(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	var grandchildren, deaths, fed, starved bool
	for seed := uint64(1); seed <= 40 && !(grandchildren && deaths && fed && starved); seed++ {
		d := afterlifeOf(t, c, seed)
		if d == nil {
			continue
		}
		heirs := d.s.Afterlife().Heirs()
		var childSurnames []string
		for _, f := range d.s.Life().Figures() {
			if f.Role == content.RoleChild && f.Alive {
				childSurnames = append(childSurnames, f.BirthName.Surname)
			}
		}
		var openingMoney float64
		for _, f := range d.s.Afterlife().Living() {
			openingMoney += f.Money
		}
		d.idle(90)
		if d.s.Stage() != engine.StageAfterlife {
			continue // the Soul had its second death or reached the Gate on the way
		}
		a := d.s.Afterlife()
		var lineageSurnames []string
		var closingMoney float64
		for _, f := range a.Living() {
			closingMoney += f.Money
			grandchildren = grandchildren || f.Generation >= 2 // children of the Life's own children
			deaths = deaths || (!f.Alive && f.Role == content.RoleChild)
			if f.Role == content.RoleChild && (f.Name == "" || f.BirthName.Surname == "") {
				t.Fatalf("descendant has no structured name: %+v", f)
			}
			if f.Generation == 1 {
				lineageSurnames = append(lineageSurnames, f.BirthName.Surname)
			}
		}
		if !slices.Equal(childSurnames, lineageSurnames) {
			t.Fatalf("seed %d: surviving children's surnames changed from %v to %v in the Afterlife", seed, childSurnames, lineageSurnames)
		}
		if math.Abs(closingMoney-openingMoney) > 1e-7 {
			t.Fatalf("seed %d: lineage births and estate transfers changed total Money from %g to %g", seed, openingMoney, closingMoney)
		}
		if heirs > 0 && a.Veneration() > 0 {
			fed = true
		}
		if heirs == 0 && a.Starving() && a.Veneration() == 0 {
			starved = true
		}
	}
	if !grandchildren || !deaths || !fed || !starved {
		t.Fatalf("the lineage must grow and die in the background, feed the Soul and starve it when extinct: "+
			"grandchildren=%v deaths=%v fed=%v starved=%v", grandchildren, deaths, fed, starved)
	}
}

// Watching the living is a Pursuit that spends Veneration: a blessing marks a living Figure.
func TestWatchingTheLivingBlesses(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	for seed := uint64(1); seed <= 40; seed++ {
		d := afterlifeOf(t, c, seed)
		if d == nil || d.s.Afterlife().Heirs() == 0 {
			continue
		}
		a := d.s.Afterlife()
		for i := 0; i < 200 && d.s.Stage() == engine.StageAfterlife; i++ {
			if slices.ContainsFunc(a.Pursuits(), func(p engine.PursuitInfo) bool { return p.ID == content.WatchPursuit && p.Available }) {
				break
			}
			d.idle(1)
		}
		if d.s.Stage() != engine.StageAfterlife || !slices.ContainsFunc(a.Pursuits(), func(p engine.PursuitInfo) bool { return p.ID == content.WatchPursuit && p.Available }) {
			continue // not open within 200 years of this seed: try the next
		}
		d.pursuit(a.Year(), content.WatchPursuit, "")
		var card *engine.Decision
		for i := 0; i < 100 && card == nil; i++ {
			if p := d.s.Pending(); p != nil {
				if p.EventID == "watch" {
					card = p
					break
				}
				d.choose(d.pick(p))
			} else if len(d.s.Advance()) == 0 {
				break
			}
		}
		if card == nil {
			continue
		}
		if card.Scene != engine.SceneCrossing || card.Mortal == nil {
			t.Fatalf("watching the living reuses the crossing scene, got %+v", card)
		}
		bless := ""
		for _, ch := range card.Choices {
			if bless == "" && strings.HasPrefix(ch.ID, content.ChoiceWatchBless+":") {
				bless = ch.ID
			}
		}
		if bless == "" {
			t.Fatalf("the Soul can afford a blessing, got %+v", card.Choices)
		}
		cost := c.Afterlife.Cycle.Watch.Bless.Cost
		before := a.Veneration()
		d.choose(bless)
		if got := a.Veneration(); got != before-cost {
			t.Fatalf("a blessing costs %d Veneration: %d → %d", cost, before, got)
		}
		if !slices.ContainsFunc(a.Living(), func(f engine.Figure) bool { return f.Blessing == 1 && f.Alive }) {
			t.Fatalf("the blessed Figure must show it, got %+v", a.Living())
		}
		return
	}
	t.Fatal("no sample seed reached a watching scene with a blessing to give")
}

// Rebirth into one's own lineage is offered rarely, only from lineages of the player's own Souls, and
// the other Souls enter the engine as recorded input, so the replay of the log is exact.
func TestRebirthIntoLineageUsesRecordedKin(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	t.Run("estate", func(t *testing.T) {
		for seed := uint64(1); seed <= 40; seed++ {
			d := afterlifeOf(t, c, seed)
			if d == nil || d.s.Afterlife().Heirs() == 0 || d.s.Life().Money().NetWorth <= 0 {
				continue
			}
			var inherited float64
			var raisedWealth bool
			for _, f := range d.s.Afterlife().Living() {
				if f.Alive && (f.Role == content.RoleSpouse || f.Role == content.RoleChild) {
					if f.InheritedMoney <= 0 || f.Money <= f.InheritedMoney {
						t.Fatalf("living heir did not receive its share of the estate: %+v", f)
					}
					inherited += f.InheritedMoney
					raisedWealth = raisedWealth || f.Wealth > 50
				}
			}
			if math.Abs(inherited-d.s.Life().Money().NetWorth) > 1e-7 || d.s.Lineage().Family.IncomeFifth <= 0 {
				t.Fatalf("estate or lineage income fifth was lost: inherited %g of net worth %g, lineage %+v", inherited, d.s.Life().Money().NetWorth, d.s.Lineage())
			}
			if !raisedWealth {
				continue // a small estate that lifts no heir above the median: look for a larger one
			}
			return
		}
		t.Fatal("no sample estate reached its living heirs and raised one above the median")
	})
	kin := []engine.Kin{{
		Soul: "other", Territory: "vietnam_north", Year: 1960, Living: 4,
		Family: engine.BirthFamily{IncomeFifth: 5, Father: engine.BirthParent{BirthYear: 1928, Name: content.PersonName{
			Display: "Phùng Văn An", Given: "An", Surname: "Phùng",
		}}},
	}}
	offered, gates := 0, 0
	isLineage := func(o engine.GateOption) bool { return o.ID == content.LineageGateID }
	for seed := uint64(1); seed <= 60; seed++ {
		play := func(withKin bool) *driver {
			d := newDriver(t, c, seed, cycleBirth)
			if withKin {
				d.s.SetKin(kin)
				d.log = append(d.log, engine.KinAction(kin))
			}
			d.until(engine.StageJudgment)
			if d.s.Verdict().Dissolution {
				return nil
			}
			d.choose(engine.ChoiceContinue)
			d.toTorment()
			d.openGate()
			return d
		}
		d := play(true)
		if d == nil || d.s.Afterlife().Heirs() != 0 { // only the other Soul's lineage can be offered here
			continue
		}
		gates++
		if !slices.ContainsFunc(d.s.Gate().Options, isLineage) {
			continue
		}
		offered++
		if offered > 1 {
			continue
		}
		if other := play(false); slices.ContainsFunc(other.s.Gate().Options, isLineage) {
			t.Fatalf("seed %d: with no other Soul and no descendants there is no lineage to be born into", seed)
		}
		d.choose(content.LineageGateID)
		d.until(engine.StageLife)
		o := d.s.Life().Origin()
		if o.Territory != "vietnam_north" || o.Year != 1960 || o.IncomeFifth != 5 {
			t.Fatalf("born into the lineage's place and time, got %+v", o)
		}
		life := d.s.Life()
		if life.Identity().BirthName.Surname != "Phùng" || life.Figures()[1].Name != "Phùng Văn An" {
			t.Fatalf("the next Life was born outside the recorded family: %+v, %+v", life.Identity(), life.Figures())
		}
		again, err := engine.ReplaySoul(c, seed, cycleBirth, d.log)
		if err != nil {
			t.Fatal(err)
		}
		if ao := again.Life().Origin(); ao != o || again.Lives() != d.s.Lives() {
			t.Fatal("the replay of the log, kin included, must rebuild the same Soul")
		}
		if again.Life().Identity().BirthName != life.Identity().BirthName {
			t.Fatal("the replay lost the inherited birth name")
		}
	}
	if offered == 0 || offered*2 > gates {
		t.Fatalf("the lineage must be offered rarely, not never: %d of %d Gates", offered, gates)
	}
}

// A rebirth into one's own lineage is born to a parent of the age of parenthood, however long the Afterlife
// has run, and a Gate that waited does not offer a lineage whose Soul has closed (ADR 0019).
func TestLineageParentFitsTheYearAndTheGateRechecksKin(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	seed, ok := seedsearch.First(1, 60, func(seed uint64) bool {
		d := afterlifeOf(t, c, seed)
		if d == nil || d.s.Afterlife().Heirs() == 0 {
			return false
		}
		d.idle(40) // the heirs of the first years are old by now
		return d.s.Stage() == engine.StageAfterlife && d.s.Afterlife().Heirs() > 0
	})
	if !ok {
		t.Fatal("no sample seed kept a living heir after forty Afterlife years")
	}
	d := afterlifeOf(t, c, seed)
	d.idle(40)
	k := d.s.Lineage()
	parent := k.Family.Father
	if k.Family.Mother.Name.Surname != "" {
		parent = k.Family.Mother
	}
	if age := k.Year - parent.BirthYear; parent.Name.Surname == "" || age < 19 || age > 40 {
		t.Fatalf("the parent of a rebirth into the lineage must be of the age of parenthood, got %+v at %d", parent, k.Year)
	}

	// The other Soul's lineage is on offer, then its Soul closes while this one waits at the Gate.
	other := []engine.Kin{{Soul: "other", Territory: "vietnam_north", Year: 1960, Living: 4,
		Family: engine.BirthFamily{IncomeFifth: 3, Father: engine.BirthParent{BirthYear: 1930, Name: content.PersonName{Display: "Phùng Văn An", Given: "An", Surname: "Phùng"}}}}}
	isLineage := func(o engine.GateOption) bool { return o.ID == content.LineageGateID }
	for seed := uint64(1); seed <= 80; seed++ {
		d := newDriver(t, c, seed, cycleBirth)
		d.s.SetKin(other)
		d.until(engine.StageJudgment)
		if d.s.Verdict().Dissolution {
			continue
		}
		d.choose(engine.ChoiceContinue)
		d.toTorment()
		d.openGate()
		if d.s.Afterlife().Heirs() != 0 || !slices.ContainsFunc(d.s.Gate().Options, isLineage) {
			continue
		}
		d.s.UpdateKin(nil) // the lineage-holder Soul closed
		if slices.ContainsFunc(d.s.Gate().Options, isLineage) {
			t.Fatalf("seed %d: the Gate still offers a lineage nobody holds", seed)
		}
		if _, err := d.s.Choose(content.LineageGateID); err == nil {
			t.Fatalf("seed %d: the lineage of a closed Soul could still be chosen", seed)
		}
		return
	}
	t.Fatal("no sample seed offered the other Soul's lineage at its Gate")
}

// Dissolution closes a Soul and the Chronicle keeps the Life of it.
func TestDissolutionClosesTheSoulIntoTheChronicle(t *testing.T) {
	t.Parallel()
	c := loadSandboxFixture(t)
	judged := func(seed uint64) *driver {
		d := newDriver(t, c, seed, cycleBirth)
		d.atheism = true
		d.until(engine.StageJudgment)
		return d
	}
	seed, ok := seedsearch.First(1, 60, func(seed uint64) bool { return judged(seed).s.Verdict().Dissolution })
	if !ok {
		t.Fatal("no fixture seed dissolved")
	}
	d := judged(seed)
	d.choose(engine.ChoiceContinue)
	rec := d.s.Chronicle()
	if !d.s.Closed() || len(rec) != 1 || rec[0].Ending != engine.EndingDissolved || rec[0].Faith == "" || rec[0].Age == 0 {
		t.Fatalf("a dissolved Soul is closed with one finished Life in the Chronicle, got closed=%v %+v", d.s.Closed(), rec)
	}
}
