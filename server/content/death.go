package content

// DeathCauseIDs fixes the order of the Territory-year mix and the seeded draw.
var DeathCauseIDs = [...]string{
	"cholera", "tuberculosis", "infection", "famine", "battle", "war", "homicide",
	"road_accident", "other_accident", "lung_cancer", "cancer", "cardiovascular",
	"liver_disease", "overdose", "other", "influenza",
}

// specialDeathCauses are assigned outside the all-age Territory-year mix.
var specialDeathCauses = []string{"end_of_worlds", "perinatal", "maternal", AssistedDyingCause, ExecutionCause}
