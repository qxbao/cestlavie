package engine_test

import (
	"reflect"
	"slices"
	"testing"

	"cestlavie/server/internal/engine"
)

// Every Year and Decision carries a scene descriptor: a Life's shows its setting and the living roster, an
// Afterlife's the Realm and the Soul's rank, a crossing the mortal world, ghostly, with the Figure met. Card
// tags override what is inferred.
func TestSceneDescriptors(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)

	// Life: inferred scene, Figures as the roster stands.
	l, err := engine.Start(c, roleSeed, roleBirth)
	if err != nil {
		t.Fatal(err)
	}
	var last engine.Year
	for l.Status() != engine.Dead {
		for _, y := range l.Advance() {
			// The UK's inferred setting, unless a card of the year tags another setting (tags override).
			if p := y.Picture; p == nil || p.Kind != engine.PictureLife ||
				p.Setting != "western_street" && (y.Year == l.Origin().Year || !slices.Contains(c.Scene.Tags.Setting, p.Setting)) {
				t.Fatalf("year %d must carry a Life scene in the setting of the UK: %+v", y.Year, p)
			}
			last = y
		}
		if p := l.Pending(); p != nil {
			if p.Picture == nil || !reflect.DeepEqual(last.Picture, p.Picture) {
				t.Fatalf("a card carries the scene of its year: %+v vs %+v", p.Picture, last.Picture)
			}
			if _, err := l.Choose(p.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	var living []engine.PictureFigure
	for _, f := range l.Figures() {
		if f.Alive && !f.Apart { // the household under the Life's roof (a grown child who moved out is apart)
			living = append(living, engine.PictureFigure{Role: f.Role, Age: f.Age, Sex: f.Sex})
		}
	}
	shown := slices.Clone(last.Picture.Figures)
	for i := range shown {
		shown[i].Outfit = "" // who is there, not what they wear (a Figure's work dresses it, ADR 0023)
	}
	if !slices.Equal(shown, living) {
		t.Fatalf("the Figures in the scene must be the living household: %v vs %v", last.Picture.Figures, living)
	}

	// Afterlife and crossing differ from the Life and from each other.
	d := intoAfterlife(t, c)
	years := d.s.Advance()
	if len(years) == 0 {
		t.Fatal("the Afterlife must run")
	}
	for _, y := range years {
		if p := y.Picture; p == nil || p.Kind != engine.PictureAfterlife || p.Realm != "shadow" || p.Ghostly ||
			p.Soul == nil || p.Soul.Role != "underworld_service" || p.Soul.RankNo < 1 {
			t.Fatalf("an Afterlife year shows its Realm and the Soul's rank: %+v", p)
		}
	}
	if p := d.s.Pending(); p != nil {
		d.choose(d.pick(p))
	}
	d.toRank("clerk")
	d.tickUntil("shadow_wander", func() bool { p := d.s.Pending(); return p != nil && p.Scene == engine.SceneCrossing })
	cross := d.s.Pending()
	m := cross.Mortal
	if p := cross.Picture; p == nil || p.Kind != engine.PictureCrossing || !p.Ghostly || p.Soul == nil || p.Setting != "western_street" ||
		len(p.Figures) != 1 || p.Figures[0].Role != m.Figure.Role || p.Figures[0].Age != m.Figure.Age {
		t.Fatalf("a crossing shows the mortal world, ghostly, with the Figure met: %+v", cross.Picture)
	}

	// Card tags override the inferred scene; an untagged card keeps it.
	for _, e := range c.Events {
		e.Scene = []string{"market", "night", "fire"}
	}
	l, err = engine.Start(c, roleSeed, roleBirth)
	if err != nil {
		t.Fatal(err)
	}
	cards := 0
	for l.Status() != engine.Dead {
		l.Advance()
		if p := l.Pending(); p != nil {
			cards++
			if q := p.Picture; q.Setting != "market" || q.Time != "night" || !slices.Equal(q.Overlays, []string{"fire"}) {
				t.Fatalf("the card's tags must override the scene: %+v", q)
			}
			if _, err := l.Choose(p.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if cards == 0 {
		t.Fatal("this seed's Life must meet a decision card")
	}
}
