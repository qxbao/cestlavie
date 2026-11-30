package engine

import (
	"encoding/json"
	"slices"
	"strings"

	"cestlavie/server/content"
)

// Kin is what the Soul knows of one of the player's other Souls on the same account: where its lineage
// lives and how many descendants it had when last seen. It is input from outside the engine, so it is
// recorded in the action log (KinAction) and ReplaySoul stays exact (ADR 0001).
type Kin struct {
	Soul      string      `json:"soul"`      // id of the other Soul
	Territory string      `json:"territory"` // where its lineage lives
	Year      int         `json:"year"`      // the mortal year it was last seen
	Living    int         `json:"living"`    // living descendants then
	Family    BirthFamily `json:"family,omitzero"`
}

// BirthFamily holds the known parents when the Rebirth Gate leads into a lineage.
type BirthFamily struct {
	Mother      BirthParent `json:"mother,omitzero"`
	Father      BirthParent `json:"father,omitzero"`
	IncomeFifth int         `json:"income_fifth,omitempty"` // known living household, 1–5
}

type BirthParent struct {
	Name      content.PersonName `json:"name"`
	BirthYear int                `json:"birth_year"`
	Faith     string             `json:"faith,omitempty"`
	Standing  string             `json:"standing,omitempty"`
}

const kinPrefix = "kin:"

// KinAction is the action-log entry that gives the Soul its view of the player's other Souls.
func KinAction(k []Kin) string {
	b, _ := json.Marshal(k)
	return kinPrefix + string(b)
}

func parseKinAction(a string) ([]Kin, bool) {
	raw, ok := strings.CutPrefix(a, kinPrefix)
	if !ok {
		return nil, false
	}
	var k []Kin
	return k, json.Unmarshal([]byte(raw), &k) == nil
}

// SetKin sets the view of the player's other Souls; one naming an unknown Territory is ignored.
func (s *Soul) SetKin(k []Kin) {
	s.kin = s.kin[:0:0]
	for _, e := range k {
		if s.c.World.Territory(e.Territory) != nil {
			s.kin = append(s.kin, e)
		}
	}
	if s.stage == StageLife { // the Life in progress (the first one, told at the start) meets them too
		s.life.familiar = len(s.kin)
		s.life.familiarAge = s.familiarAge(s.lives)
	}
	if s.stage == StageGate && s.gate != nil && !s.gate.Forced {
		s.refreshGate()
	}
}

// refreshGate draws the offer of the lineage again from the Kin the Soul knows now, so a Gate that has
// waited does not offer a lineage whose Soul has closed (ADR 0019). The other options stay as they were.
func (s *Soul) refreshGate() {
	g := s.gate
	g.opts = slices.DeleteFunc(slices.Clone(g.opts), func(o content.GateOption) bool { return o.ID == content.LineageGateID })
	if s.heir = s.lineageHeir(); s.heir != nil {
		g.opts = append(g.opts, s.lineageOption())
	}
	g.Options = nil
	for _, o := range g.opts {
		g.Options = append(g.Options, gateOptionView(s.c, o))
	}
}

// familiarAge draws the age at which Life number `life` meets a familiar stranger (-1: never). It reads its
// own stream, so the Life it belongs to draws exactly what it always did.
func (s *Soul) familiarAge(life int) int {
	cfg := &s.c.Afterlife.Cycle.Familiar
	rng := newRand(mix(s.seed, life, 7))
	if len(s.kin) == 0 || rng.Float64() >= cfg.Chance {
		return -1
	}
	return cfg.Age[0] + rng.IntN(cfg.Age[1]-cfg.Age[0]+1)
}

// Kin returns the player's other Souls the engine was told about.
func (s *Soul) Kin() []Kin { return append([]Kin(nil), s.kin...) }

// Endings of a Life in the Chronicle.
const (
	EndingReborn    = "reborn"    // left through a Rebirth Gate
	EndingDissolved = "dissolved" // Dissolution: deliberate atheism
	EndingAbiding   = "abiding"   // Abiding: left the Cycle
	EndingKalpa     = "kalpa"     // crossed the Kalpa at the End of the Three Worlds
)

// LifeRecord is what the Chronicle keeps of one Life of a Soul.
type LifeRecord struct {
	Identity  Identity `json:"identity"`
	No        int      `json:"no"` // 1 = the first Life
	BirthYear int      `json:"birth_year"`
	Territory string   `json:"territory"`
	Faith     string   `json:"faith"`
	Age       int      `json:"age"`
	Legacy    Legacy   `json:"legacy"`
	Realm     string   `json:"realm"`  // the Realm Judgment sent the Soul to ("" after Dissolution)
	Realms    []string `json:"realms"` // every Realm of the Afterlife, in order
	Role      string   `json:"role"`   // the Afterlife Role held at the end ("" if none)
	Rank      string   `json:"rank"`
	Ending    string   `json:"ending"`    // "" while the Soul has not left this Life's Afterlife yet
	Kalpa     int      `json:"kalpa"`     // the Kalpa the Life was lived in
	Scenarios []string `json:"scenarios"` // the World Line scenarios the Life lived through
	// Shifts are the World Line Shifts the Life made (ADR 0031), in the order it made them.
	Shifts         []WorldShift `json:"shifts,omitempty"`
	AfterlifeDeeds []Deed       `json:"afterlife_deeds,omitempty"`
}

// Chronicle returns the record of every Life the Soul has lived, the one in progress last.
func (s *Soul) Chronicle() []LifeRecord {
	records := slices.Clone(s.records)
	for i := range records {
		records[i].Identity.Gifts = slices.Clone(records[i].Identity.Gifts)
		records[i].AfterlifeDeeds = slices.Clone(records[i].AfterlifeDeeds)
	}
	if s.after != nil && len(records) > 0 {
		last := &records[len(records)-1]
		last.AfterlifeDeeds = s.after.Deeds()
		if last.Ending == "" { // the Afterlife in progress: the Realms reached so far
			last.Realms = slices.Clone(s.after.visited)
		}
	}
	return records
}

// Closed reports whether the Soul ended for good: Dissolution or Abiding.
func (s *Soul) Closed() bool { return s.stage == StageDissolved || s.stage == StageAbiding }

// Lineage is where the Soul's own descendants live and how many are alive now (zero value: none).
func (s *Soul) Lineage() Kin {
	if s.after != nil && s.after.ly != nil {
		a := s.after
		return Kin{Territory: a.death.terr.ID, Year: a.MortalYear(), Living: a.Heirs(),
			Family: a.ly.birthFamily(a.c, a.death.terr, a.MortalYear())}
	}
	return s.seen
}

// closeRecord finishes the record of the Life in progress with how its Afterlife ended.
func (s *Soul) closeRecord(ending string) {
	if len(s.records) == 0 {
		return
	}
	r := &s.records[len(s.records)-1]
	r.Ending = ending
	if a := s.after; a != nil {
		r.Realms = append([]string(nil), a.visited...)
		if v := a.Role(); v != nil {
			r.Role, r.Rank = v.ID, v.Rank
		}
	}
}

// heir is a lineage a rebirth can be born into: the player's own, here or on another Soul.
// lineageHeir draws whether the Gate offers a rebirth into one's own lineage and into which: rarely,
// weighted by how many descendants each lineage has. It reads its own stream, so a Gate without a
// lineage draws exactly what it always did.
func (s *Soul) lineageHeir() *Kin {
	cfg := &s.c.Afterlife.Cycle.Rebirth
	var cands []Kin
	if a := s.after; a != nil && a.Heirs() > 0 {
		cands = append(cands, s.Lineage())
	}
	for _, k := range s.kin {
		if k.Living > 0 {
			cands = append(cands, k)
		}
	}
	if len(cands) == 0 {
		return nil
	}
	rng := newRand(mix(s.seed, s.lives-1, 5))
	if rng.Float64() >= cfg.Chance {
		return nil
	}
	total := 0
	for _, h := range cands {
		total += h.Living
	}
	r := rng.IntN(total)
	for _, h := range cands {
		if r < h.Living {
			return &h
		}
		r -= h.Living
	}
	return &cands[len(cands)-1]
}

func (s *Soul) lineageOption() content.GateOption { return s.c.Afterlife.Cycle.Rebirth.Option }
