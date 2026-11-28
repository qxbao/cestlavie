package content

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// Illness arcs and social ties in mortality (ADR 0013 decision 4). A sudden death draw whose cause is the
// long-illness side of a disease (Disease.From) may instead start an arc: symptoms, a diagnosis card, a care
// choice, yearly treatment years, then remission or death with the disease's cause. Every rate lives in life.yml.

// Fact ids the illness arc reads and writes; facts.yml declares them (checked by checkIllness).
const (
	FactIllness      = "illness"       // value fact: the active disease
	FactIllnessStage = "illness_stage" // symptoms | diagnosed
	FactIllnessCare  = "illness_care"  // none | traditional | standard | intensive
	FactIllnessEarly = "illness_early" // flag: caught early by screening
	FactSurvivor     = "survivor"      // flag: lived through a serious illness
)

// Illness is the `illness` block of life.yml.
type Illness struct {
	// Escalate multiplies the arc's yearly death chance for every year since onset (>= 1).
	Escalate float64 `yaml:"escalate"`
	// EarlyDeathMult and EarlyRemissionMult apply when screening caught the illness early.
	EarlyDeathMult     float64 `yaml:"early_death_mult"`
	EarlyRemissionMult float64 `yaml:"early_remission_mult"`
	// SurvivorHazard is the lasting extra death hazard of a survivor (>= 1).
	SurvivorHazard float64        `yaml:"survivor_hazard"`
	Diseases       []Disease      `yaml:"diseases"`
	Care           []Care         `yaml:"care"`
	CostDiscounts  []CostDiscount `yaml:"cost_discounts"`
	Screening      Screening      `yaml:"screening"`
	Chronic        []Chronic      `yaml:"chronic"`
	// RiskMods scale the death hazard and the onset of chronic conditions by the option the Life holds in a
	// lifestyle group (diet).
	RiskMods []RiskMod `yaml:"risk_mods"`
}

// Disease is one arc. From is the cause of the death draw it plays out; Cause is what the Life dies of.
type Disease struct {
	ID    string `yaml:"id"`
	Label string `yaml:"label"`
	From  string `yaml:"from"`
	Cause string `yaml:"cause"`
	// Share is the chance that a death draw of cause From at an eligible age becomes this arc.
	Share           float64  `yaml:"share"`
	MinAge          int      `yaml:"min_age"`
	MaxAge          int      `yaml:"max_age"`
	FromYear        int      `yaml:"from_year"`
	ToYear          int      `yaml:"to_year"`
	Territories     []string `yaml:"territories"` // empty = all
	Sex             string   `yaml:"sex"`         // empty = both
	Screenable      bool     `yaml:"screenable"`  // screening may catch it early
	DelayYears      [2]int   `yaml:"delay_years"` // years from symptoms to the diagnosis card
	DeathChance     float64  `yaml:"death_chance"`
	RemissionChance float64  `yaml:"remission_chance"`
	// CareFrom is the year from which standard and intensive care exist for this disease.
	CareFrom   int    `yaml:"care_from"`
	HealthLoss int    `yaml:"health_loss"` // Health lost every year of the arc
	Symptoms   string `yaml:"symptoms"`    // line when symptoms begin
	Early      string `yaml:"early"`       // line when screening finds it early
	Remission  string `yaml:"remission"`   // line when it recedes
	Diagnosis  string `yaml:"diagnosis"`   // id of the planned diagnosis card
}

// Care is how an illness is treated. Modern care (standard, intensive) works only from Disease.CareFrom.
type Care struct {
	ID            string  `yaml:"id"`
	Modern        bool    `yaml:"modern"`
	DeathMult     float64 `yaml:"death_mult"`
	RemissionMult float64 `yaml:"remission_mult"`
	Cost          float64 `yaml:"cost"` // yearly, in years of median income
	Text          string  `yaml:"text"` // the yearly line while the Life is treated
}

// CostDiscount lowers the cost of care where public health care or insurance exists.
type CostDiscount struct {
	Territories []string `yaml:"territories"`
	FromYear    int      `yaml:"from_year"`
	ToYear      int      `yaml:"to_year"`
	Mult        float64  `yaml:"mult"`
}

// Screening is the "Khám sức khỏe" lifestyle option: it finds hidden chronic conditions and may catch an arc early.
type Screening struct {
	Group       string  `yaml:"group"`
	Option      string  `yaml:"option"`
	MinAge      int     `yaml:"min_age"`
	FindChance  float64 `yaml:"find_chance"`  // yearly chance to find each hidden chronic condition
	EarlyChance float64 `yaml:"early_chance"` // chance that a screenable arc starts early
}

// Chronic is a condition found only at a check-up, or by chance when it brings a Life to a doctor.
type Chronic struct {
	ID          string      `yaml:"id"`
	FromYear    int         `yaml:"from_year"`
	Territories []string    `yaml:"territories"`
	Onset       []AgeChance `yaml:"onset"`        // yearly chance, by the age band that ends at To
	FindChance  float64     `yaml:"find_chance"`  // yearly chance of being found without a check-up
	Hazard      float64     `yaml:"hazard"`       // hazard multiplier while it is not known
	KnownHazard float64     `yaml:"known_hazard"` // hazard multiplier once known (treated)
	Found       string      `yaml:"found"`        // line when it is found
}

// AgeChance is a yearly chance that holds up to and including the age To.
type AgeChance struct {
	To     int     `yaml:"to"`
	Chance float64 `yaml:"chance"`
}

// RiskMod scales the death hazard (and chronic onset) by the lifestyle option the Life holds.
type RiskMod struct {
	Group  string  `yaml:"group"`
	Option string  `yaml:"option"`
	Mult   float64 `yaml:"mult"`
}

// SocialTies is the hazard multiplier of living with few ties (1in8b v0.5.80).
type SocialTies struct {
	FromAge        int     `yaml:"from_age"`
	NoPartner      float64 `yaml:"no_partner"`  // no living spouse or partner
	NoChildren     float64 `yaml:"no_children"` // no living child
	Alone          float64 `yaml:"alone"`       // on top of both: no one at all in the household
	LowRelations   float64 `yaml:"low_relations"`
	RelationsBelow int     `yaml:"relations_below"`
	Max            float64 `yaml:"max"` // cap on the product
}

// Disease returns the disease with the id (nil if none).
func (il *Illness) Disease(id string) *Disease {
	for i := range il.Diseases {
		if il.Diseases[i].ID == id {
			return &il.Diseases[i]
		}
	}
	return nil
}

// CareOf returns the care with the id (nil if none).
func (il *Illness) CareOf(id string) *Care {
	for i := range il.Care {
		if il.Care[i].ID == id {
			return &il.Care[i]
		}
	}
	return nil
}

// InEra reports whether the disease can start in the Territory and year.
func (d *Disease) InEra(territory string, year int) bool {
	return year >= d.FromYear && (d.ToYear == 0 || year <= d.ToYear) && (len(d.Territories) == 0 || slices.Contains(d.Territories, territory))
}

// InEra reports whether the condition exists in the Territory and year.
func (c *Chronic) InEra(territory string, year int) bool {
	return year >= c.FromYear && (len(c.Territories) == 0 || slices.Contains(c.Territories, territory))
}

// ChanceAt returns the yearly chance of the age band the age falls in.
func ChanceAt(bands []AgeChance, age int) float64 {
	for _, b := range bands {
		if age <= b.To {
			return b.Chance
		}
	}
	return 0
}

// CostMult is the share of the care cost the Life pays in the Territory and year.
func (il *Illness) CostMult(territory string, year int) float64 {
	m := 1.0
	for _, d := range il.CostDiscounts {
		if year >= d.FromYear && (d.ToYear == 0 || year <= d.ToYear) && (len(d.Territories) == 0 || slices.Contains(d.Territories, territory)) {
			m = math.Min(m, d.Mult)
		}
	}
	return m
}

func (b *Bundle) checkIllness(add func(file string, err error)) {
	il := &b.Life.Illness
	bad := func(format string, a ...any) { add("life.yml", fmt.Errorf("illness: "+format, a...)) }
	if len(il.Diseases) == 0 {
		return // arcs are optional
	}
	if il.Escalate < 1 || il.SurvivorHazard < 1 || il.EarlyDeathMult <= 0 || il.EarlyRemissionMult <= 0 {
		bad("escalate and survivor_hazard must be >= 1; early_death_mult and early_remission_mult > 0")
	}
	for _, id := range []string{FactIllness, FactIllnessStage, FactIllnessCare, FactIllnessEarly, FactSurvivor} {
		if b.Fact(id) == nil {
			bad("facts.yml must declare the fact %q", id)
		}
	}
	if f := b.Fact(FactIllness); f != nil {
		for _, d := range il.Diseases {
			if f.Value(d.ID) == nil {
				bad("fact %q has no value %q", FactIllness, d.ID)
			}
		}
	}
	for fact, values := range map[string][]string{FactIllnessStage: {"symptoms", "diagnosed"}, FactIllnessCare: {"none", "traditional", "standard", "intensive"}} {
		if f := b.Fact(fact); f != nil {
			for _, v := range values {
				if f.Value(v) == nil {
					bad("fact %q has no value %q", fact, v)
				}
			}
		}
	}
	terrs := func(where string, ids []string) {
		for _, t := range ids {
			if b.World.Territory(t) == nil {
				bad("%s: unknown Territory %q", where, t)
			}
		}
	}
	seen := map[string]bool{}
	for _, d := range il.Diseases {
		w := "disease " + d.ID
		if d.ID == "" || seen[d.ID] || strings.TrimSpace(d.Label) == "" {
			bad("%s: empty or duplicate id, or no label", w)
		}
		seen[d.ID] = true
		if !slices.Contains(DeathCauseIDs[:], d.From) {
			bad("%s: from %q is not a cause of the Territory-year mix", w, d.From)
		}
		if strings.TrimSpace(b.Life.DeathCauses[d.Cause]) == "" {
			bad("%s: cause %q has no death_causes text", w, d.Cause)
		}
		if !(d.Share > 0 && d.Share <= 1) || !(d.DeathChance > 0 && d.DeathChance < 1) || d.RemissionChance < 0 || d.RemissionChance >= 1 {
			bad("%s: share within (0,1], death_chance within (0,1), remission_chance within [0,1)", w)
		}
		if d.MinAge < 18 || d.MaxAge < d.MinAge || d.DelayYears[0] < 0 || d.DelayYears[1] < d.DelayYears[0] || d.HealthLoss < 0 || d.HealthLoss > 10 {
			bad("%s: min_age >= 18, max_age >= min_age, delay_years [lo,hi], health_loss within [0,10]", w)
		}
		if d.Sex != "" && d.Sex != "male" && d.Sex != "female" {
			bad("%s: sex must be male or female", w)
		}
		terrs(w, d.Territories)
		if d.Symptoms == "" || d.Remission == "" || (d.Screenable && d.Early == "") {
			bad("%s: symptoms, remission (and early for a screenable disease) lines are required", w)
		}
		if ev := b.Event(d.Diagnosis); ev == nil || !ev.Planned {
			bad("%s: diagnosis %q must be a planned card", w, d.Diagnosis)
		}
	}
	for _, id := range []string{"none", "traditional", "standard", "intensive"} {
		c := il.CareOf(id)
		if c == nil || c.DeathMult <= 0 || c.RemissionMult < 0 || c.Cost < 0 || c.Cost > 5 || (id != "none" && c.Text == "") {
			bad("care %q is missing or invalid (death_mult > 0, remission_mult >= 0, cost within [0,5], text)", id)
		}
	}
	for _, d := range il.CostDiscounts {
		if !(d.Mult >= 0 && d.Mult <= 1) {
			bad("cost_discounts: mult within [0,1]")
		}
		terrs("cost_discounts", d.Territories)
	}
	s := il.Screening
	if g := b.lifestyleGroup(s.Group); g == nil || g.Option(s.Option) == nil {
		bad("screening: unknown lifestyle group %q or option %q", s.Group, s.Option)
	}
	if s.FindChance < 0 || s.FindChance > 1 || s.EarlyChance < 0 || s.EarlyChance > 1 || s.MinAge < 18 {
		bad("screening: chances within [0,1], min_age >= 18")
	}
	for _, c := range il.Chronic {
		if f := b.Fact(c.ID); f == nil || len(f.Values) > 0 {
			bad("chronic %q must be a declared flag fact", c.ID)
		}
		if c.Hazard < 1 || c.KnownHazard < 1 || c.Hazard < c.KnownHazard || c.Found == "" || len(c.Onset) == 0 || c.FindChance < 0 || c.FindChance > 1 {
			bad("chronic %q: hazard >= known_hazard >= 1, a found line, onset bands, find_chance within [0,1]", c.ID)
		}
		for _, a := range c.Onset {
			if a.Chance < 0 || a.Chance > 1 {
				bad("chronic %q: onset chance within [0,1]", c.ID)
			}
		}
		terrs("chronic "+c.ID, c.Territories)
	}
	for _, m := range il.RiskMods {
		if g := b.lifestyleGroup(m.Group); g == nil || g.Option(m.Option) == nil || m.Mult <= 0 {
			bad("risk_mods: unknown lifestyle option %s.%s or mult <= 0", m.Group, m.Option)
		}
	}
}

// checkSocialTies validates the social-ties multipliers of the mortality block.
func (b *Bundle) checkSocialTies(add func(file string, err error)) {
	t := b.Life.Modifiers.SocialTies
	if t == nil {
		return
	}
	for _, m := range []float64{t.NoPartner, t.NoChildren, t.Alone, t.LowRelations} {
		if m < 1 {
			add("life.yml", fmt.Errorf("mortality_modifiers.social_ties: multipliers must be >= 1"))
			return
		}
	}
	if t.Max < 1 || t.FromAge < 18 || t.RelationsBelow < 0 || t.RelationsBelow > 100 {
		add("life.yml", fmt.Errorf("mortality_modifiers.social_ties: max >= 1, from_age >= 18, relations_below within [0,100]"))
	}
}

func (b *Bundle) lifestyleGroup(id string) *LifestyleGroup {
	for i := range b.Investment.Lifestyle {
		if b.Investment.Lifestyle[i].ID == id {
			return &b.Investment.Lifestyle[i]
		}
	}
	return nil
}
