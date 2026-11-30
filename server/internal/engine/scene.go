package engine

import (
	"slices"

	"cestlavie/server/content"
)

// Kinds of Picture.
const (
	PictureLife      = "life"      // a year or card of a Life
	PictureAfterlife = "afterlife" // a year or card of an Afterlife, or a stage scene
	PictureCrossing  = "crossing"  // the mortal world seen from the Afterlife
)

// Picture is the scene descriptor sent with every Year and Decision. It names what to draw and holds no
// drawing: the web composes layers from it out of its own part atlas. Every name is a tag of the scene
// vocabulary (content/scene_vocab.yml), a Realm id, a Role id or a Role rank id.
type Picture struct {
	Kind     string          `json:"kind"`
	Setting  string          `json:"setting,omitempty"` // Territory and era setting of a Life or crossing
	Era      string          `json:"era,omitempty"`
	Costume  string          `json:"costume,omitempty"` // the dress of the Figures by Territory and era
	Time     string          `json:"time,omitempty"`
	Season   string          `json:"season,omitempty"`
	Weather  string          `json:"weather,omitempty"`
	Figures  []PictureFigure `json:"figures,omitempty"` // the living Figures of the roster at their age
	Props    []string        `json:"props,omitempty"`
	Focal    string          `json:"focal,omitempty"` // a prop tag of the card that the stage puts at its centre
	Overlays []string        `json:"overlays,omitempty"`
	Realm    string          `json:"realm,omitempty"` // Afterlife: the backdrop
	Depth    int             `json:"depth,omitempty"` // Afterlife: level of the Realm in its Cosmology
	Soul     *PictureSoul    `json:"soul,omitempty"`  // Afterlife and crossing: the silhouette of the Soul
	Ghostly  bool            `json:"ghostly,omitempty"`
	// What the Life does, so the scene can dress it and hand it its tools: its work outfit (a name of the vocabulary's
	// outfits, "student" at school) and the household trade (the Life's largest business, else the family_trade fact).
	Outfit string `json:"outfit,omitempty"`
	Trade  string `json:"trade,omitempty"`
}

// PictureFigure is a Figure standing in the scene.
type PictureFigure struct {
	Role string `json:"role"`
	Age  int    `json:"age"`
	Sex  string `json:"sex,omitempty"` // drawn from the Figure, not its role (a spouse or partner may be either)
	// Outfit is the outfit of the Figure's work (ADR 0023): its Occupation's, "student" at school, "" otherwise.
	Outfit string `json:"outfit,omitempty"`
}

// PictureSoul is the Soul's silhouette: by Role and rank, a faint wandering spirit without a Role.
type PictureSoul struct {
	Role   string `json:"role,omitempty"`
	Rank   string `json:"rank,omitempty"`
	RankNo int    `json:"rank_no,omitempty"` // 1 = bottom of the ladder
	Ranks  int    `json:"ranks,omitempty"`
}

// sceneHash is a splitmix64 hash of two numbers: the deterministic draw of a scene, which takes nothing from
// the Life's random stream.
func sceneHash(a, b uint64) uint64 {
	z := a<<32 ^ b + 0x9e3779b97f4a7c15
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

func pickFrom(pool []string, h uint64) string {
	if len(pool) == 0 {
		return ""
	}
	return pool[h%uint64(len(pool))]
}

// draw picks the time of day, season and weather of a year from the vocabulary's pools.
func (p *Picture) draw(v *content.SceneVocab, a, b uint64) {
	h := sceneHash(a, b)
	p.Time = pickFrom(v.Draw.Time, h)
	p.Season = pickFrom(v.Draw.Season, h>>16)
	p.Weather = pickFrom(v.Draw.Weather, h>>32)
}

// tag lays the scene tags of a card over the inferred scene.
func (p *Picture) tag(v *content.SceneVocab, tags []string) {
	for _, t := range tags {
		switch v.Group(t) {
		case content.SceneSetting:
			p.Setting = t
		case content.SceneEra:
			p.Era = t
		case content.SceneTime:
			p.Time = t
		case content.SceneSeason:
			p.Season = t
		case content.SceneWeather:
			p.Weather = t
		case content.SceneProp:
			p.Props = addOnce(p.Props, t)
			if v.IsFocal(t) {
				p.Focal = t
			}
		case content.SceneOverlay:
			p.Overlays = addOnce(p.Overlays, t)
		}
	}
}

func addOnce(s []string, t string) []string {
	if t == "" || slices.Contains(s, t) {
		return s
	}
	return append(s, t)
}

// picture is the scene of the Life's current year; tags are the scene tags of the card, if any.
func (l *Life) picture(tags []string) *Picture {
	v := l.c.Scene
	p := &Picture{Kind: PictureLife}
	p.Setting, p.Era, p.Costume = v.SettingAt(l.terr.ID, l.year)
	// A rural home in a Territory drawn as a city is drawn as its village instead (the Western street has no village
	// art of its own, so it stays).
	if l.residenceKind == "rural" && p.Setting == "city" {
		p.Setting = "village"
	}
	p.draw(v, l.seed^uint64(l.birthYear), uint64(l.year)) // the seed keeps two Lives of one year apart; the draw does not touch the Life RNG
	apart, abroad := l.apartRoles(), l.terr.ID != l.origin.Territory
	for _, f := range l.figures {
		if l.underRoof(f, apart, abroad) || f.Alive && !apart[f.Role] && !isHousehold(f.Role) {
			p.Figures = append(p.Figures, PictureFigure{Role: f.Role, Age: f.Age, Sex: f.Sex, Outfit: l.figureOutfit(&f)})
		}
	}
	p.Outfit, p.Trade = l.sceneOutfit(), l.sceneTrade()
	for _, id := range []string{l.main, l.second} {
		p.Props = addOnce(p.Props, v.PursuitProps[id])
	}
	p.tag(v, tags)
	return p
}

// sceneOutfit is the outfit of the Life's work: its Occupation's while it holds one, "student" at school.
func (l *Life) sceneOutfit() string {
	if job := l.work.job; job != nil && !l.work.retired {
		return job.Outfit
	}
	if l.inSchool() {
		return content.WorkStudent
	}
	return ""
}

// figureOutfit is the outfit of a Figure's work: its Occupation's, "student" at school, "" at home or retired.
func (l *Life) figureOutfit(f *Figure) string {
	switch f.Work {
	case "", content.WorkHomemaker, content.WorkUnemployed, content.WorkRetired:
		return ""
	case content.WorkStudent:
		return content.WorkStudent
	}
	if o := l.c.Occupation(f.Work); o != nil {
		return o.Outfit
	}
	return ""
}

// sceneTrade is the household's trade: the Life's largest business, else the family_trade fact drawn at birth.
func (l *Life) sceneTrade() string {
	trade, scale := "", 0.0
	for _, b := range l.investment.businesses {
		if b.Scale > scale {
			trade, scale = b.def.ID, b.Scale
		}
	}
	if trade == "" {
		trade = l.facts["family_trade"]
	}
	return trade
}

// soulPicture is the silhouette of the Soul by Role and rank.
func (a *Afterlife) soulPicture() *PictureSoul {
	if a.role == nil {
		return &PictureSoul{}
	}
	return &PictureSoul{Role: a.role.ID, Rank: a.role.Ranks[a.rank].ID, RankNo: a.rank + 1, Ranks: len(a.role.Ranks)}
}

// picture is the scene of the Afterlife's current year: the Realm backdrop and the Soul.
func (a *Afterlife) picture(tags []string) *Picture {
	p := &Picture{Kind: PictureAfterlife, Realm: a.realm.ID, Depth: a.realm.Depth, Soul: a.soulPicture()}
	p.tag(a.c.Scene, tags)
	return p
}

// crossingPicture is the mortal world as seen from the Afterlife: the Territory of the dead Life on the
// mortal clock, tinted ghostly, with the Soul as a translucent shadow and the Figure met, if any.
func (a *Afterlife) crossingPicture(m MortalView, tags []string) *Picture {
	v := a.c.Scene
	p := &Picture{Kind: PictureCrossing, Ghostly: true, Soul: a.soulPicture()}
	p.Setting, p.Era, p.Costume = v.SettingAt(m.Territory, m.Year)
	p.draw(v, a.seed^uint64(a.death.year), uint64(m.Year))
	if m.Figure != nil {
		p.Figures = []PictureFigure{{Role: m.Figure.Role, Age: m.Figure.Age, Sex: m.Figure.Sex}}
	}
	p.tag(v, tags)
	return p
}
