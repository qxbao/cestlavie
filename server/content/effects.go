package content

import (
	"fmt"
	"math"

	"gopkg.in/yaml.v3"
)

// Effects combines integer stat deltas with an optional amount in years of median income.
type Effects struct {
	Stats map[string]int
	Money float64
}

func (e *Effects) UnmarshalYAML(n *yaml.Node) error {
	var fields map[string]yaml.Node
	if err := n.Decode(&fields); err != nil {
		return err
	}
	*e = Effects{Stats: make(map[string]int, len(fields))}
	for key, value := range fields {
		if key == "money" {
			if err := value.Decode(&e.Money); err != nil {
				return err
			}
			if math.IsNaN(e.Money) || math.IsInf(e.Money, 0) {
				return fmt.Errorf("money effect must be finite")
			}
			continue
		}
		// Stats move in whole points: yaml would silently truncate -28.6 to -28, so a fraction is an error.
		var delta float64
		if err := value.Decode(&delta); err != nil {
			return err
		}
		if delta != math.Trunc(delta) {
			return fmt.Errorf("effect %s: %v is not a whole number (stats move in whole points; only money takes fractions)", key, delta)
		}
		e.Stats[key] = int(delta)
	}
	return nil
}

// ConversionDevotion is the Devotion a Life without a Faith gains when it takes one up. Authored Conversions lower
// Devotion (the new Faith is held less deeply than the old one was), which reads backwards for a Life that held none.
const ConversionDevotion = 5

// EffectsFor is the outcome's effects for a Life of the given Faith: a Conversion of a Life without a Faith raises
// Devotion by ConversionDevotion instead of lowering it.
func (o Outcome) EffectsFor(faith string) Effects {
	d, ok := o.Effects.Stats["devotion"]
	if o.Faith == "" || faith != "none" || !ok || d >= ConversionDevotion {
		return o.Effects
	}
	stats := make(map[string]int, len(o.Effects.Stats))
	for k, v := range o.Effects.Stats {
		stats[k] = v
	}
	stats["devotion"] = ConversionDevotion
	return Effects{Stats: stats, Money: o.Effects.Money}
}
