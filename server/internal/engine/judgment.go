package engine

import (
	"cestlavie/server/content"
)

// Verdict is the result of Judgment: where a finished Life's Soul goes first.
type Verdict struct {
	Faith string `json:"faith"` // the Faith that judged ("none" at birth is judged as the Territory's default Faith)
	// Dissolution: the Life ended in confirmed deliberate atheism, so the Soul is not judged into a Realm.
	Dissolution bool   `json:"dissolution,omitempty"`
	Cosmology   string `json:"cosmology,omitempty"`
	Realm       string `json:"realm,omitempty"`
	// Role is the Afterlife Role the Soul takes up on arrival ("" if no Role's entry condition holds).
	Role string `json:"role,omitempty"`
	Text string `json:"text"` // the qualitative Judgment scene; no numbers
}

// Judge decides a Life's first Realm and Afterlife Role from its Faith's declarative rules over the neutral
// Deed log and Devotion (ADR 0002). Only a confirmed deliberate atheism leads to Dissolution; "no religion"
// at birth is judged as the default Faith its Territory declares in world.yml.
func Judge(c *content.Bundle, territory, faith string, atheist bool, devotion, age int, deeds []Deed) *Verdict {
	a := c.Afterlife
	if atheist {
		return &Verdict{Faith: "none", Dissolution: true, Text: a.Texts.Dissolution}
	}
	if faith == "none" {
		faith = c.World.Territory(territory).DefaultFaith
	}
	counts := make(map[string]int, len(c.Life.Deeds))
	for _, d := range c.Life.Deeds {
		counts[d] = 0
	}
	for _, d := range deeds {
		counts[d.Kind]++
	}
	j := a.JudgmentFor(faith)
	env := content.JudgmentEnv{Faith: faith, Devotion: devotion, Deeds: counts, Age: age}
	r := j.Decide(env)
	v := &Verdict{Faith: faith, Cosmology: j.Cosmology, Realm: r.Realm, Text: r.Text}
	env.Realm = r.Realm
	if role := a.RoleFor(j.Cosmology, env); role != nil {
		v.Role = role.ID
	}
	return v
}
