package content

import "fmt"

// Repetition is the repetition control of life.yml (ADR 0013, decision 2).
type Repetition struct {
	// SeenWeight multiplies the draw weight of a card the Soul met in an earlier Life (0 < w <= 1).
	SeenWeight float64 `yaml:"seen_weight"`
	// MomentRepeat is "on_change": a repeatable Moment told before is told again only after the Life's situation
	// changed; "always" turns this off.
	MomentRepeat string `yaml:"moment_repeat"`
	// Busy: a year that already holds OtherLines lines before its Moments draws at most MaxMoments of them.
	Busy struct {
		OtherLines int `yaml:"other_lines"`
		MaxMoments int `yaml:"max_moments"`
	} `yaml:"busy"`
	// Small caps the cards marked `small: true`: Cap per Life, at least Cooldown years apart.
	Small struct {
		Cap      int `yaml:"cap"`
		Cooldown int `yaml:"cooldown"`
	} `yaml:"small"`
}

func (b *Bundle) checkRepetition(add func(file string, err error)) {
	r := b.Life.Repetition
	if r == nil {
		return
	}
	bad := func(format string, a ...any) { add("life.yml", fmt.Errorf("repetition: "+format, a...)) }
	if !(r.SeenWeight > 0 && r.SeenWeight <= 1) {
		bad("seen_weight %v is outside (0,1]", r.SeenWeight)
	}
	if r.MomentRepeat != "on_change" && r.MomentRepeat != "always" {
		bad("moment_repeat must be on_change or always")
	}
	if r.Busy.OtherLines < 0 || r.Busy.MaxMoments < 0 || r.Busy.OtherLines > 0 && r.Busy.MaxMoments < 1 {
		bad("busy needs other_lines >= 0 and max_moments >= 1")
	}
	if r.Small.Cap < 1 || r.Small.Cooldown < 0 {
		bad("small needs cap >= 1 and cooldown >= 0")
	}
}
