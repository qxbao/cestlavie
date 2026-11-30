package engine

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"cestlavie/server/content"
)

// Identity is the player's presentation and the structured name inherited by the Life.
type Identity struct {
	Name           string             `json:"name"`
	BirthName      content.PersonName `json:"birth_name"`
	Sex            string             `json:"sex"`
	Temperament    string             `json:"temperament"`
	Gifts          []string           `json:"gifts,omitempty"` // Skill IDs
	MarriedSurname string             `json:"married_surname,omitempty"`
	override       string
}

const giftSkillBonus = 8

func birthNameOverride(name string) (string, error) {
	name = strings.TrimSpace(name)
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) > 80 || strings.ContainsFunc(name, unicode.IsControl) {
		return "", fmt.Errorf("name must contain at most 80 characters and no control characters")
	}
	return name, nil
}

func (l *Life) applyBirthTraits() {
	rng := newRand(mix(l.seed, 0, 13))
	l.identity.Temperament = content.Temperaments[rng.IntN(len(content.Temperaments))]
	count := rng.IntN(3)
	if count == 0 {
		return
	}
	first := rng.IntN(len(content.Skills))
	l.identity.Gifts = append(l.identity.Gifts, content.Skills[first])
	if count == 2 {
		second := rng.IntN(len(content.Skills) - 1)
		if second >= first {
			second++
		}
		l.identity.Gifts = append(l.identity.Gifts, content.Skills[second])
	}
	for _, skill := range l.identity.Gifts {
		l.skills[skill] = clamp100(l.skills[skill] + giftSkillBonus)
	}
}

// applyGateTraits sets the Temperament and adds the Gifts a Rebirth Gate option chose (ADR 0022) over the drawn ones.
func (l *Life) applyGateTraits(temperament string, gifts []string) {
	if temperament != "" {
		l.identity.Temperament = temperament
	}
	for _, skill := range gifts {
		if !slices.Contains(l.identity.Gifts, skill) {
			l.identity.Gifts = append(l.identity.Gifts, skill)
			l.skills[skill] = clamp100(l.skills[skill] + giftSkillBonus)
		}
	}
}

// Identity returns the Life's name and the traits it was born with.
func (l *Life) Identity() Identity {
	id := l.identity
	id.Gifts = slices.Clone(id.Gifts)
	return id
}
