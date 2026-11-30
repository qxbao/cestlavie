package content

import (
	"math"

	"cestlavie/server/internal/fmath"
)

// Age-specific mortality model.
//
// A Territory–year carries three mortality parameters: u5 (probability of dying before age 5),
// adult (45q15, probability of dying between exact ages 15 and 60) and old (a multiplier on
// the hazard at age 60 relative to the extrapolated adult curve; 1 = continuous). Together they
// define a full yearly death probability by age:
//
//   - age 0 and 1–4: split of u5, infants carrying a fixed share of the deaths;
//   - age 5–14: a fraction of the age 1–4 hazard, never below the age-15 adult hazard;
//   - age 15–59: Gompertz hazard normalised so that survival over 15–60 is exactly 1−adult;
//   - age 60+: Gompertz hazard with a steeper slope, starting at old × the extrapolated hazard.
const (
	// MaxAge is the age at which death is certain.
	MaxAge = 120

	infantExponent = 0.55 // 1−q0 = (1−u5)^infantExponent
	adultSlope     = 0.07 // yearly growth of the hazard between 15 and 59
	oldSlope       = 0.095
)

// Mortality is the yearly death probability by age for one Territory–year.
type Mortality struct {
	U5, Adult, Old float64

	q0, q14, q514 float64
	h15, h60      float64
}

// NewMortality builds the curve from the three parameters.
func NewMortality(u5, adult, old float64) Mortality {
	m := Mortality{U5: u5, Adult: adult, Old: old}
	m.q0 = 1 - fmath.Pow(1-u5, infantExponent)
	m.q14 = 1 // u5 = 1 leaves no infant survivors to condition on (0/0)
	if u5 < 1 {
		m.q14 = 1 - fmath.Pow((1-u5)/(1-m.q0), 0.25)
	}
	m.h15 = -fmath.Log(1-adult) * adultSlope / fmath.Expm1(45*adultSlope)
	m.q514 = math.Max(0.25*m.q14, 1-fmath.Exp(-0.8*m.h15))
	m.h60 = old * m.h15 * fmath.Exp(45*adultSlope)
	return m
}

// Q returns the probability of dying during the year lived at the given age.
func (m *Mortality) Q(age int) float64 {
	switch {
	case age < 0:
		return 0
	case age == 0:
		return m.q0
	case age < 5:
		return m.q14
	case age < 15:
		return m.q514
	case age < 60:
		return gompertz(m.h15, adultSlope, age-15)
	case age < MaxAge:
		return gompertz(m.h60, oldSlope, age-60)
	default:
		return 1
	}
}

// gompertz is the probability of dying within the year that starts t years after the curve's
// origin, for a hazard h·e^(slope·t).
func gompertz(h, slope float64, t int) float64 {
	cum := h / slope * fmath.Exp(slope*float64(t)) * fmath.Expm1(slope)
	return 1 - fmath.Exp(-cum)
}

// LifeExpectancy is the mean age at death implied by the curve (deaths counted mid-year).
func (m *Mortality) LifeExpectancy() float64 {
	alive, e := 1.0, 0.0
	for a := 0; a <= MaxAge; a++ {
		q := m.Q(a)
		e += alive * q * (float64(a) + 0.5)
		alive *= 1 - q
	}
	return e
}

// CohortSurvival follows the base mortality of a birth cohort as it ages in this Territory.
func (t *Territory) CohortSurvival(birthYear int) []float64 {
	survival := make([]float64, MaxAge+2)
	survival[0] = 1
	for age := 0; age <= MaxAge; age++ {
		survival[age+1] = survival[age] * (1 - t.At(birthYear+age).Mortality.Q(age))
	}
	return survival
}
