package balance

import (
	"io/fs"

	"cestlavie/server/content"
)

// Load reads the content for a bulk simulation with every Imprint muted (MuteImprints).
func Load(fsys fs.FS) (*content.Bundle, error) {
	c, err := content.Load(fsys)
	if err == nil {
		MuteImprints(c)
	}
	return c, err
}

// MuteImprints takes every effect of the Imprints out of c (ADR 0030, decided with the user 2026-12-01): Imprints are
// meant to swing a Life hard, so the balance gates measure the paths without them. Cards gated on `imprint.<id>` and
// an Imprint's Gate options and Hidden lines still play.
func MuteImprints(c *content.Bundle) {
	for _, im := range c.Afterlife.Imprints {
		im.Start, im.Skills, im.SkillGrowth, im.Yearly, im.CardWeights, im.Gifts = content.Effects{}, nil, nil, nil, nil, nil
		im.Heat, im.Mortality, im.Income, im.Temperament = 0, 0, 0, ""
	}
}
