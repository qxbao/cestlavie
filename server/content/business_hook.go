package content

import "fmt"

// BusinessHook is the `business` hook of an outcome (arc extensions, part B): exactly one of sell (sell the weakest
// business now), close (close it and take what a closure gives back) or open (the Life takes over a business of
// this type without paying its capital, for example from an ageing parent).
type BusinessHook struct {
	Sell  bool   `yaml:"sell"`
	Close bool   `yaml:"close"`
	Open  string `yaml:"open"`
}

func (h *BusinessHook) validate(b *Bundle) error {
	n := 0
	for _, set := range []bool{h.Sell, h.Close, h.Open != ""} {
		if set {
			n++
		}
	}
	if n != 1 {
		return fmt.Errorf("business needs exactly one of sell, close or open")
	}
	if h.Open != "" {
		for _, def := range b.Investment.Businesses {
			if def.ID == h.Open && !def.Dark {
				return nil
			}
		}
		return fmt.Errorf("broken reference business open=%q (a bright business type)", h.Open)
	}
	return nil
}
