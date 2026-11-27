package content

import (
	"errors"
	"fmt"
	"slices"
	"sort"
)

// SceneGroups are the groups of the scene vocabulary. A card tag belongs to exactly one group.
const (
	SceneSetting = "setting"
	SceneEra     = "era"
	SceneTime    = "time"
	SceneSeason  = "season"
	SceneWeather = "weather"
	SceneProp    = "prop"
	SceneOverlay = "overlay"
)

// SceneTags lists the names of each group.
type SceneTags struct {
	Setting []string `yaml:"setting"`
	Era     []string `yaml:"era"`
	Time    []string `yaml:"time"`
	Season  []string `yaml:"season"`
	Weather []string `yaml:"weather"`
	Prop    []string `yaml:"prop"`
	Overlay []string `yaml:"overlay"`
}

// SceneDraw holds the pools the deterministic draw picks from.
type SceneDraw struct {
	Time    []string `yaml:"time"`
	Season  []string `yaml:"season"`
	Weather []string `yaml:"weather"`
}

// SettingFrom is the setting and the costume of a Territory from a year on.
type SettingFrom struct {
	From    int    `yaml:"from"`
	Setting string `yaml:"setting"`
	Era     string `yaml:"era"`
	Costume string `yaml:"costume"`
}

// SceneVocab is the vocabulary of scene descriptors and the data the engine infers a scene from.
type SceneVocab struct {
	Tags         SceneTags                `yaml:"tags"`
	Draw         SceneDraw                `yaml:"draw"`
	Settings     map[string][]SettingFrom `yaml:"settings"`
	PursuitProps map[string]string        `yaml:"pursuit_props"`
	Costumes     []string                 `yaml:"costumes"`    // the dress names the web atlas draws
	Outfits      []string                 `yaml:"outfits"`     // the work outfit names the portrait atlas draws
	Focal        []string                 `yaml:"focal"`       // prop tags that, on a card, become the focal puppet or prop
	StageFocal   map[string]string        `yaml:"stage_focal"` // stage id (judgment) → the focal tag of that stage

	group map[string]string // tag → group
}

// Group returns the group a tag belongs to ("" if the tag is not in the vocabulary).
func (v *SceneVocab) Group(tag string) string { return v.group[tag] }

// IsFocal reports whether a card's prop tag becomes the focal of its scene.
func (v *SceneVocab) IsFocal(tag string) bool { return slices.Contains(v.Focal, tag) }

// SettingAt returns the setting, era and costume of a Territory in a year ("" if the Territory has none).
func (v *SceneVocab) SettingAt(territory string, year int) (setting, era, costume string) {
	for _, s := range v.Settings[territory] {
		if s.From > year {
			break
		}
		setting, era, costume = s.Setting, s.Era, s.Costume
	}
	return setting, era, costume
}

func (b *Bundle) loadScene(files map[string][]byte, add func(file string, err error)) {
	raw, ok := files["scene_vocab.yml"]
	if !ok {
		add("scene_vocab.yml", errors.New("file missing"))
		b.Scene = &SceneVocab{}
		return
	}
	v := &SceneVocab{}
	b.Scene = v
	if err := decode(raw, v); err != nil {
		add("scene_vocab.yml", err)
		return
	}
	v.group = map[string]string{}
	groups := map[string][]string{
		SceneSetting: v.Tags.Setting, SceneEra: v.Tags.Era, SceneTime: v.Tags.Time, SceneSeason: v.Tags.Season,
		SceneWeather: v.Tags.Weather, SceneProp: v.Tags.Prop, SceneOverlay: v.Tags.Overlay,
	}
	names := make([]string, 0, len(groups))
	for g := range groups {
		names = append(names, g)
	}
	sort.Strings(names)
	for _, g := range names {
		if len(groups[g]) == 0 {
			add("scene_vocab.yml", fmt.Errorf("tags.%s is empty", g))
		}
		for _, t := range groups[g] {
			if prev, dup := v.group[t]; dup {
				add("scene_vocab.yml", fmt.Errorf("tag %q is in both %s and %s", t, prev, g))
			}
			v.group[t] = g
		}
	}
	pools := []struct {
		group string
		pool  []string
	}{{SceneTime, v.Draw.Time}, {SceneSeason, v.Draw.Season}, {SceneWeather, v.Draw.Weather}}
	for _, p := range pools {
		if len(p.pool) == 0 {
			add("scene_vocab.yml", fmt.Errorf("draw.%s is empty", p.group))
		}
		for _, t := range p.pool {
			if v.group[t] != p.group {
				add("scene_vocab.yml", fmt.Errorf("draw.%s: %q is not a %s tag", p.group, t, p.group))
			}
		}
	}
}

// checkScene validates the parts of the vocabulary that refer to the World and the Pursuits.
func (b *Bundle) checkScene(add func(file string, err error)) {
	v := b.Scene
	if v == nil || v.group == nil {
		return
	}
	bad := func(format string, a ...any) { add("scene_vocab.yml", fmt.Errorf(format, a...)) }
	ids := make([]string, 0, len(v.Settings))
	for id := range v.Settings {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if b.World != nil && b.World.Territory(id) == nil {
			bad("settings: unknown territory %q", id)
		}
		for i, s := range v.Settings[id] {
			if v.group[s.Setting] != SceneSetting {
				bad("settings.%s: %q is not a setting tag", id, s.Setting)
			}
			if v.group[s.Era] != SceneEra {
				bad("settings.%s: %q is not an era tag", id, s.Era)
			}
			if !slices.Contains(v.Costumes, s.Costume) {
				bad("settings.%s: %q is not a listed costume", id, s.Costume)
			}
			if i > 0 && s.From <= v.Settings[id][i-1].From {
				bad("settings.%s: entries must be in ascending order of from", id)
			}
		}
		if b.World != nil && v.Settings[id][0].From > b.World.From {
			bad("settings.%s: the first entry must start at or before year %d", id, b.World.From)
		}
	}
	if b.World != nil {
		for _, t := range b.World.Territories {
			if len(v.Settings[t.ID]) == 0 {
				bad("settings: Territory %q has no setting", t.ID)
			}
		}
	}
	if len(v.Costumes) == 0 {
		bad("costumes is empty")
	}
	// Keep these names aligned with the scene vocabulary schema and the portrait atlas.
	for _, outfit := range v.Outfits {
		switch outfit {
		case "farmer", "worker", "office", "trader", "soldier", "clergy", "healer", "student", "underworld", "artist":
		default:
			bad("outfits: unsupported outfit %q", outfit)
		}
	}
	for _, t := range v.Focal {
		if v.group[t] != SceneProp {
			bad("focal: %q is not a prop tag", t)
		}
	}
	for stage, t := range v.StageFocal {
		if !v.IsFocal(t) {
			bad("stage_focal: %q of stage %q is not a focal tag", t, stage)
		}
	}
	pursuits := make([]string, 0, len(v.PursuitProps))
	for id := range v.PursuitProps {
		pursuits = append(pursuits, id)
	}
	sort.Strings(pursuits)
	for _, id := range pursuits {
		if b.Pursuit(id) == nil {
			bad("pursuit_props: unknown pursuit %q", id)
		}
		if v.group[v.PursuitProps[id]] != SceneProp {
			bad("pursuit_props.%s: %q is not a prop tag", id, v.PursuitProps[id])
		}
	}
}

// checkSceneTags validates the scene tags of one card; what names it in errors.
func (b *Bundle) checkSceneTags(what string, tags []string) []error {
	var errs []error
	for _, t := range tags {
		if b.Scene == nil || b.Scene.group[t] == "" {
			errs = append(errs, fmt.Errorf("%s: unknown scene tag %q", what, t))
		}
	}
	return errs
}
