package engine

import (
	"strings"

	"cestlavie/server/content"
)

// Verdict is the result of Judgment: where a finished Life's Soul goes first.
type Verdict struct {
	// Faith is the Faith that judged ("none" at birth is judged as the Territory's default Faith), written
	// "faith:branch" when a denomination judged (e.g. "christian:catholic").
	Faith string `json:"faith"`
	// Dissolution: the Life ended in confirmed deliberate atheism, so the Soul is not judged into a Realm.
	Dissolution bool   `json:"dissolution,omitempty"`
	Cosmology   string `json:"cosmology,omitempty"`
	Realm       string `json:"realm,omitempty"`
	// Role is the Afterlife Role the Soul takes up on arrival ("" if no Role's entry condition holds).
	Role string `json:"role,omitempty"`
	Text string `json:"text"` // the qualitative Judgment scene; no numbers
}

// JudgeAs decides a Life's first Realm and Afterlife Role from its Faith's declarative rules over the neutral
// Deed log and Devotion (ADR 0002). Only a confirmed deliberate atheism leads to Dissolution; "no religion"
// at birth is judged as the default Faith its Territory declares in world.yml.
func JudgeAs(c *content.Bundle, territory, faith, branch string, atheist bool, devotion, age int, deeds []Deed) *Verdict {
	return judgeAs(c, territory, faith, branch, atheist, devotion, age, deeds, "", nil, false)
}

func judgeAs(c *content.Bundle, territory, faith, branch string, atheist bool, devotion, age int, deeds []Deed, deathCause string, facts map[string]any, remembered bool) *Verdict {
	a := c.Afterlife
	if atheist {
		return &Verdict{Faith: "none", Dissolution: true, Text: a.Texts.Dissolution}
	}
	note := ""
	if faith == "none" {
		faith = c.World.Territory(territory).DefaultFaith
		if sl := c.Life.SystemLines; sl != nil && sl.Faith.JudgedAs != "" && sl.Faith.Names[faith] != "" {
			note = strings.ReplaceAll(sl.Faith.JudgedAs, "{dao}", sl.Faith.Names[faith]) + " "
		}
	}
	if branch == "" { // "no religion" judged as the Territory's default Faith joins its main denomination
		branch = c.World.Territory(territory).MainBranch(faith)
	}
	counts := make(map[string]int, len(c.Life.Deeds))
	for _, d := range c.Life.Deeds {
		counts[d] = 0
	}
	for _, d := range deeds {
		counts[d.Kind]++
	}
	j := a.JudgmentForBranch(faith, branch)
	env := content.JudgmentEnv{Faith: faith, Branch: branch, Devotion: devotion, Deeds: counts, Age: age, DeathCause: deathCause, Facts: facts, Remembered: remembered}
	r := j.Decide(env)
	label := faith
	if branch != "" {
		label = faith + ":" + branch
	}
	v := &Verdict{Faith: label, Cosmology: j.Cosmology, Realm: r.Realm, Text: note + r.Text}
	env.Realm = r.Realm
	if role := a.RoleFor(j.Cosmology, env); role != nil {
		v.Role = role.ID
	}
	return v
}

// Judge is JudgeAs for a Life of the main denomination of its Faith in the Territory.
func Judge(c *content.Bundle, territory, faith string, atheist bool, devotion, age int, deeds []Deed) *Verdict {
	return JudgeAs(c, territory, faith, c.World.Territory(territory).MainBranch(faith), atheist, devotion, age, deeds)
}
