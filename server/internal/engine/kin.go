package engine

import (
	"slices"
	"strings"
	"unicode"

	"cestlavie/server/content"
)

// Friends and kin (ADR 0013, decision 7). Everything numeric comes from life.yml `figures.kin`; nothing here
// draws from the Life's RNG, so closeness, grief and remembrance never move the rest of a Life's draws.

const (
	kinNameStream = 18 // mix salt of the redraws of a clashing name
	kinTwinStream = 19 // mix salt of the twin draws
	kinRememberAt = 20 // mix salt of the choice of a remembrance offset and line
	// figureIllStream is the mix salt of the draws that turn a Figure's death into a last illness.
	figureIllStream = 21
	// youngerSiblingStream is the mix salt of the yearly draw of a younger brother or sister.
	youngerSiblingStream = 22
)

// remembrance is a line scheduled for a year after a close Figure died.
type remembrance struct {
	figure int // the Figure's ID
	year   int
	years  int // years after the death (picks the line)
}

// sharesRoof reports whether the Figure lives under the same roof as the Life this year.
func (l *Life) sharesRoof(f *Figure, roof string) bool {
	switch roof {
	case "home":
		return l.atHome()
	case "always":
		return true
	case "child":
		return f.Age < l.leaveAge()
	}
	return false
}

// kinDrift moves a living Figure's attachment for the year: up with the shared roof and the Focus, down slowly
// once the silence has lasted. An estranged Figure gains nothing and is not in contact. A Figure who lives
// elsewhere fades through fadeApart instead.
func (l *Life) kinDrift(f *Figure, focus string, apart map[string]bool) {
	k := &l.c.Life.Figures.Kin
	rc, ok := k.Roles[f.Role]
	if !ok || apart[f.Role] {
		return
	}
	if f.Contact == 0 {
		f.Contact = l.year
	}
	gain := 0
	if !f.Estranged {
		if l.sharesRoof(f, rc.Roof) {
			gain += rc.Shared
		}
		if kf, ok := k.Focus[focus]; ok && slices.Contains(kf.Roles, f.Role) {
			gain += kf.Gain
		}
	}
	switch {
	case gain > 0:
		f.Attachment, f.Contact, l.figDirty = min(100, f.Attachment+gain), l.year, true
	case l.year-f.Contact > k.SilenceAfter && f.Attachment > k.Floor && rc.Silence > 0:
		f.Attachment, l.figDirty = max(k.Floor, f.Attachment-rc.Silence), true
	}
}

// grief is the Happiness and Relations lost when the Figure dies: (attachment/AttachmentDiv + years known/YearsDiv)
// × the weight of the role, softer for a Figure who died after a long life or a last illness, heavier for a best
// friend. Zeros when the death is not felt.
func (l *Life) grief(f Figure) (happiness, relations int) {
	g := &l.c.Life.Figures.Kin.Grief
	if g.AttachmentDiv == 0 || f.Attachment < g.MinAttachment {
		return 0, 0
	}
	w, ok := g.Weights[f.Role]
	if !ok {
		w = g.Weights["default"]
	}
	known := 0
	if f.Met > 0 {
		known = max(0, l.year-f.Met)
	}
	points := (float64(f.Attachment)/float64(g.AttachmentDiv) + float64(known)/float64(g.YearsDiv)) * w
	if f.BestOf != "" {
		points *= g.BestFriendMult
	}
	if g.LongLifeAge > 0 && f.Age >= g.LongLifeAge {
		points *= g.LongLifeMult
	}
	if il := l.c.Life.Figures.Kin.Illness; il != nil && f.IllUntil > 0 { // the loss was seen coming
		points *= il.GriefMult
	}
	lost := max(0, min(g.Max, int(points+0.5)))
	if lost == 0 {
		return 0, 0
	}
	return -lost, -int(float64(lost)*g.RelationsShare + 0.5)
}

// scheduleRemembrance plans the line about a close Figure who died: a year or two later, by content.
func (l *Life) scheduleRemembrance(f Figure) {
	rm := &l.c.Life.Figures.Kin.Remembrance
	if len(rm.Years) == 0 || f.Attachment < rm.MinAttachment && !slices.Contains(rm.AlwaysRoles, f.Role) {
		return
	}
	years := rm.Years[int(mix(l.seed, f.ID, kinRememberAt)%uint64(len(rm.Years)))]
	l.remembered = append(l.remembered, remembrance{figure: f.ID, year: l.year + years, years: years})
}

// remembrances returns the lines due this year.
func (l *Life) remembrances() []Entry {
	var out []Entry
	for i := 0; i < len(l.remembered); {
		r := l.remembered[i]
		if r.year > l.year {
			i++
			continue
		}
		l.remembered = slices.Delete(l.remembered, i, i+1)
		f := l.figures[r.figure-1]
		lines := l.c.Life.Figures.Kin.Remembrance.RemembranceFor(f.Role, r.years, l.terr.ID)
		if len(lines) == 0 {
			continue
		}
		line := lines[int(mix(l.seed, f.ID, kinRememberAt+1)%uint64(len(lines)))]
		out = append(out, Entry{EventID: "figure_remembrance", Text: strings.ReplaceAll(line.Text, "{name}", f.Name), Kind: KindSystem, Tone: content.TonePlain})
	}
	return out
}

// bestFriends makes a close friend the best friend once per stage of life (childhood, the teens), and keeps the
// best-friend fact in step with the living ones.
func (l *Life) bestFriends() []Entry {
	cfg := &l.c.Life.Figures.Kin.BestFriend
	if len(cfg.Stages) == 0 {
		return nil
	}
	var out []Entry
	age := l.Age()
	for _, st := range cfg.Stages {
		if age < st.Ages[0] || age > st.Ages[1] || slices.ContainsFunc(l.figures, func(f Figure) bool { return f.BestOf == st.ID }) {
			continue
		}
		pick := -1
		for i, f := range l.figures {
			if f.Alive && f.Role == content.RoleFriend && !f.Estranged && f.BestOf == "" && f.Attachment >= cfg.MinAttachment &&
				(pick < 0 || f.Attachment > l.figures[pick].Attachment) {
				pick = i
			}
		}
		if pick < 0 {
			continue
		}
		l.figures[pick].BestOf, l.figDirty = st.ID, true
		out = append(out, Entry{EventID: "figure_best_friend", Text: strings.ReplaceAll(st.Text, "{name}", l.figures[pick].Name), Kind: KindSystem, Tone: content.ToneGood})
	}
	if cfg.Fact != "" {
		_, has := l.facts[cfg.Fact]
		alive := slices.ContainsFunc(l.figures, func(f Figure) bool { return f.Alive && f.BestOf != "" })
		switch {
		case alive && !has:
			l.setFacts(&content.FactHook{Set: []string{cfg.Fact}})
		case !alive && has:
			l.setFacts(&content.FactHook{Clear: []string{cfg.Fact}})
		}
	}
	return out
}

// closest is the index of the living Figure of the role with the highest attachment (-1 if none).
func (l *Life) closest(role string) int {
	pick := -1
	for i, f := range l.figures {
		if f.Alive && f.Role == role && (pick < 0 || f.Attachment > l.figures[pick].Attachment) {
			pick = i
		}
	}
	return pick
}

// hookKin applies the `kin` hook: bond changes, estrangement and reconciliation of the closest Figure of a role.
// A gain does not reach an estranged Figure.
func (l *Life) hookKin(hooks []content.KinHook) {
	for _, h := range hooks {
		for _, role := range h.Roles() {
			i := l.closest(role)
			if i < 0 {
				continue
			}
			f := &l.figures[i]
			switch {
			case h.Estrange:
				f.Estranged = true
			case h.Reconcile:
				f.Estranged, f.Contact = false, l.year
			}
			if h.Bond > 0 && !f.Estranged {
				f.Attachment, f.Contact = min(100, f.Attachment+h.Bond), l.year
			} else if h.Bond < 0 {
				f.Attachment = max(0, f.Attachment+h.Bond)
			}
			l.figDirty = true
		}
	}
}

// fitsAsPartner reports whether a friend is close, unestranged and of an age to become the partner now.
func (l *Life) fitsAsPartner(f Figure) bool {
	k := &l.c.Life.Figures.Kin
	return k.CloseAt > 0 && f.Alive && f.Role == content.RoleFriend && !f.Estranged && f.Attachment >= k.CloseAt &&
		f.Age >= k.FriendPartner.MinAge && abs(f.Age-l.Age()) <= k.FriendPartner.AgeGap
}

// friendBecomesPartner promotes the closest suitable friend to the partner, unless the Life is already paired.
func (l *Life) friendBecomesPartner() {
	if l.hasAlive(content.RolePartner) || l.hasAlive(content.RoleSpouse) {
		return
	}
	if pick := l.friendPartnerPick(); pick >= 0 {
		f := &l.figures[pick]
		f.Role = content.RolePartner
		f.Attachment = min(100, f.Attachment+l.c.Life.Figures.Kin.FriendPartner.Bonus)
		f.Contact, l.figDirty = l.year, true
	}
}

// friendPartnerPick is the index of the closest friend who fits as the partner (-1 if none).
func (l *Life) friendPartnerPick() int {
	pick := -1
	for i, f := range l.figures {
		if l.fitsAsPartner(f) && (pick < 0 || f.Attachment > l.figures[pick].Attachment) {
			pick = i
		}
	}
	return pick
}

// kinEnv counts who the Life is close to and estranged from, by role (mother and father also as "parent").
func (l *Life) kinEnv() content.KinEnv {
	k := &l.c.Life.Figures.Kin
	env := content.KinEnv{Close: map[string]int{}, Estranged: map[string]int{}, Ill: map[string]int{}, Eldest: -1, Youngest: -1}
	for _, f := range l.figures {
		if !f.Alive {
			continue
		}
		if f.Role == content.RoleChild {
			env.Eldest = max(env.Eldest, f.Age)
			if env.Youngest < 0 || f.Age < env.Youngest {
				env.Youngest = f.Age
			}
		}
		bump := func(m map[string]int) {
			m[f.Role]++
			if f.Role == content.RoleMother || f.Role == content.RoleFather {
				m[content.KinParent]++
			}
		}
		if k.CloseAt > 0 && f.Attachment >= k.CloseAt {
			bump(env.Close)
		}
		if f.Estranged {
			bump(env.Estranged)
		}
		if f.IllUntil > 0 {
			bump(env.Ill)
		}
		if f.BestOf != "" {
			env.Best++
		}
		if f.Role == content.RoleSibling && f.Age <= 2 && !f.Twin {
			env.Baby++
		}
		if l.fitsAsPartner(f) {
			env.Friend++
		}
	}
	return env
}

// ── names and twins ──

// foldGroups lists a base letter followed by its accented forms, so a given name can be compared without them.
var foldGroups = []string{
	"aàáạảãâầấậẩẫăằắặẳẵäåā", "eèéẹẻẽêềếệểễëē", "iìíịỉĩïī", "oòóọỏõôồốộổỗơờớợởỡöøō",
	"uùúụủũưừứựửữüū", "yỳýỵỷỹÿ", "nñ", "cç", "dđ",
}

var foldMap = func() map[rune]rune {
	m := map[rune]rune{}
	for _, g := range foldGroups {
		r := []rune(g)
		for _, v := range r[1:] {
			m[v] = r[0]
		}
	}
	return m
}()

// foldName lowers a given name and strips its diacritics and everything that is not a letter, so Hòa and Hoa clash.
func foldName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if !unicode.IsLetter(r) {
			continue
		}
		if f, ok := foldMap[r]; ok {
			r = f
		}
		b.WriteRune(r)
	}
	return b.String()
}

// namesClash reports whether two given names are the same after folding, or one letter apart for longer names.
func namesClash(a, b string, nearMinLen int) bool {
	ra, rb := []rune(foldName(a)), []rune(foldName(b))
	if len(ra) == 0 || len(rb) == 0 {
		return false
	}
	if slices.Equal(ra, rb) {
		return true
	}
	return nearMinLen > 0 && min(len(ra), len(rb)) >= nearMinLen && abs(len(ra)-len(rb)) <= 1 && oneEditApart(ra, rb)
}

// oneEditApart reports whether two different rune strings differ by one substitution, insertion or deletion.
func oneEditApart(a, b []rune) bool {
	if len(a) < len(b) {
		a, b = b, a
	}
	i := 0
	for i < len(b) && a[i] == b[i] {
		i++
	}
	if len(a) == len(b) {
		return slices.Equal(a[i+1:], b[i+1:])
	}
	return slices.Equal(a[i+1:], b[i:])
}

// nameTaken reports whether a newborn sibling or child would clash with the given name of the Life, a living
// parent, sibling or child.
func (l *Life) nameTaken(given string) bool {
	near := l.c.Life.Figures.Kin.Names.NearMinLen
	if namesClash(l.identity.BirthName.Given, given, near) {
		return true
	}
	return slices.ContainsFunc(l.figures, func(f Figure) bool {
		return f.Alive && (f.Role == content.RoleSibling || f.Role == content.RoleChild || isParent(f.Role)) &&
			namesClash(f.BirthName.Given, given, near)
	})
}

// displayTaken reports whether a full name is the Life's own or any Figure's, living or dead.
func (l *Life) displayTaken(display string) bool {
	return display == l.identity.Name || display == l.identity.BirthName.Display ||
		slices.ContainsFunc(l.figures, func(f Figure) bool { return f.Name == display || f.BirthName.Display == display })
}

func isParent(role string) bool { return role == content.RoleMother || role == content.RoleFather }

// parentNameTaken reports whether the Life's own given name would clash with a living parent's.
func (l *Life) parentNameTaken(given string) bool {
	near := l.c.Life.Figures.Kin.Names.NearMinLen
	return slices.ContainsFunc(l.figures, func(f Figure) bool {
		return f.Alive && isParent(f.Role) && namesClash(f.BirthName.Given, given, near)
	})
}

// twinBorn draws, from a stream of its own, whether a birth is twins.
func (l *Life) twinBorn(salt int) bool {
	rate := l.c.Life.Figures.Kin.Twins.Rate
	return rate > 0 && newRand(mix(l.seed, len(l.figures)*64+salt, kinTwinStream)).Float64() < rate
}

// fillKinNames fills {friend}, {mother}, {father}, {sibling} and {estranged} with the closest living Figure of the role.
func (l *Life) fillKinNames(text string) string {
	for _, role := range []string{"friend", "mother", "father", "sibling"} {
		if tag := "{" + role + "}"; strings.Contains(text, tag) {
			name := ""
			if i := l.closest(role); i >= 0 {
				name = l.figures[i].Name
			}
			text = strings.ReplaceAll(text, tag, name)
		}
	}
	// {parents} names the parents still alive, "cha mẹ" or the one left: a card for either parent no longer says
	// "cha mẹ" to a Life whose mother has died (2026-12-02 playtest).
	if strings.Contains(text, "{parents}") || strings.Contains(text, "{Parents}") {
		words := "cha mẹ"
		switch mother, father := l.firstAlive(content.RoleMother) >= 0, l.firstAlive(content.RoleFather) >= 0; {
		case mother && !father:
			words = "mẹ"
		case father && !mother:
			words = "cha"
		}
		text = strings.ReplaceAll(text, "{parents}", words)
		text = strings.ReplaceAll(text, "{Parents}", strings.ToUpper(words[:1])+words[1:])
	}
	if strings.Contains(text, "{estranged}") {
		name := ""
		for _, f := range l.figures {
			if f.Alive && f.Estranged {
				name = f.Name
				break
			}
		}
		text = strings.ReplaceAll(text, "{estranged}", name)
	}
	return text
}
