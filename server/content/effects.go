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
		var delta int
		if err := value.Decode(&delta); err != nil {
			return err
		}
		e.Stats[key] = delta
	}
	return nil
}
