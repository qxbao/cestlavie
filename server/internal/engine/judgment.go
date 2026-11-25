package engine

import (
	"cestlavie/server/content"
)

// Verdict is the result of Judgment: where a finished Life's Soul goes first.
type Verdict struct {
	Faith string `json:"faith"` // the Faith that judged ("none" at birth is judged as folk religion)
	// Dissolution: the Life ended in confirmed deliberate atheism, so the Soul is not judged into a Realm.
	Dissolution bool   `json:"dissolution,omitempty"`
	Cosmology   string `json:"cosmology,omitempty"`
	Realm       string `json:"realm,omitempty"`
	Text        string `json:"text"` // the qualitative Judgment scene; no numbers
}

// folkFaith is what a Life recorded as "no religion" is judged as: its Territory's folk religion.
const folkFaith = "folk"

// Judge decides a Life's first Realm from its Faith's declarative rules over the neutral Deed log and
// Devotion (ADR 0002). Only a confirmed deliberate atheism leads to Dissolution; "no religion" at
// birth is judged as folk religion and goes to the Underworld.
func Judge(c *content.Bundle, faith string, atheist bool, devotion, age int, deeds []Deed) *Verdict {
	a := c.Afterlife
	if atheist {
		return &Verdict{Faith: "none", Dissolution: true, Text: a.Texts.Dissolution}
	}
	if faith == "none" {
		faith = folkFaith
	}
	counts := make(map[string]int, len(c.Life.Deeds))
	for _, d := range c.Life.Deeds {
		counts[d] = 0
	}
	for _, d := range deeds {
		counts[d.Kind]++
	}
	j := a.JudgmentFor(faith)
	r := j.Decide(content.JudgmentEnv{Faith: faith, Devotion: devotion, Deeds: counts, Age: age})
	return &Verdict{Faith: faith, Cosmology: j.Cosmology, Realm: r.Realm, Text: r.Text}
}
