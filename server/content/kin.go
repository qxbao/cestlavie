package content

import (
	"fmt"
	"slices"
	"strings"
)

// Friends and kin (ADR 0013, decision 7): how close the people around a Life are, how that drifts with shared time
// and silence, who the best friend is, how a death is grieved and remembered, who may become a partner, twins and
// the names given to newborn siblings and children. Every rate here is content (life.yml `figures.kin`).

// KinRole is the yearly drift of attachment for one role of Figure.
type KinRole struct {
	// Shared is the attachment gained every year the Figure shares the roof with the Life.
	Shared int `yaml:"shared"`
	// Silence is the attachment lost every year after SilenceAfter years without contact.
	Silence int `yaml:"silence"`
	// Roof says when the Figure counts as sharing the roof: "home" (the Life is a child still at home),
	// "always" (while not apart) or "child" (the Figure is under the leaving age). Empty: never.
	Roof string `yaml:"roof"`
}

// KinFocus is the attachment a Focus gives to the listed roles every year it is the active Focus.
type KinFocus struct {
	Gain  int      `yaml:"gain"`
	Roles []string `yaml:"roles"`
}

// BestStage is a stretch of the Life in which one friend may become the best friend (at most one per stage).
type BestStage struct {
	ID   string `yaml:"id"`
	Ages []int  `yaml:"ages"` // [min, max], both included
	Text string `yaml:"text"` // {name} is the friend
}

// BestFriendConfig picks the best friend from the close friends.
type BestFriendConfig struct {
	MinAttachment int         `yaml:"min_attachment"`
	Fact          string      `yaml:"fact"` // the flag fact held while a best friend is alive ("" for none)
	Stages        []BestStage `yaml:"stages"`
}

// FriendPartnerConfig says which friend may become a partner and what the step adds.
type FriendPartnerConfig struct {
	MinAge int `yaml:"min_age"`
	AgeGap int `yaml:"age_gap"` // the largest age difference to the Life
	Bonus  int `yaml:"bonus"`   // attachment added when the friend becomes a partner
}

// GriefConfig scales the loss when a Figure dies: (attachment/AttachmentDiv + yearsKnown/YearsDiv) × the role's weight,
// × BestFriendMult for a best friend, × LongLifeMult for a Figure who reached LongLifeAge, rounded and capped at Max.
type GriefConfig struct {
	MinAttachment  int                `yaml:"min_attachment"` // below this the death is not felt
	AttachmentDiv  int                `yaml:"attachment_div"`
	YearsDiv       int                `yaml:"years_div"`
	Weights        map[string]float64 `yaml:"weights"`
	BestFriendMult float64            `yaml:"best_friend_mult"`
	LongLifeAge    int                `yaml:"long_life_age"`
	LongLifeMult   float64            `yaml:"long_life_mult"`
	Max            int                `yaml:"max"`
	RelationsShare float64            `yaml:"relations_share"` // Relations lost, as a share of the Happiness lost
	// Facts sets a flag fact by the dead Figure's role when the death is felt (ADR 0036), set again (its year
	// renewed) at each such death, so the adaptation baseline can carry the mourning for years through fact_age.
	Facts map[string]string `yaml:"facts"`
}

// RemembranceLine is a line of the remembrance of a dead Figure; {name} is replaced.
type RemembranceLine struct {
	Roles       []string `yaml:"roles"`
	Years       []int    `yaml:"years"`       // years after the death (1 or 2) the line is for
	Territories []string `yaml:"territories"` // empty: everywhere
	Text        string   `yaml:"text"`
}

// RemembranceConfig schedules a line about the dead one, Years after the death, for a Figure the Life was close to.
type RemembranceConfig struct {
	MinAttachment int `yaml:"min_attachment"`
	// AlwaysRoles are remembered whatever the attachment: a parent's, a spouse's or a child's death day is kept even
	// when the two had drifted apart.
	AlwaysRoles []string          `yaml:"always_roles"`
	Years       []int             `yaml:"years"` // the offsets one of which is drawn (without the Life's RNG)
	Lines       []RemembranceLine `yaml:"lines"`
}

// KinTwins is the chance of twins.
type KinTwins struct {
	Rate float64 `yaml:"rate"` // of a birth: the player's own (a twin sibling) or a child's
}

// KinNames keeps newborn siblings and children from sharing a name.
type KinNames struct {
	Retries    int `yaml:"retries"`      // draws before the name is accepted anyway
	NearMinLen int `yaml:"near_min_len"` // names this long or longer also clash at one letter apart
}

// KinConfig is life.yml `figures.kin`; without it the Figures keep their attachment as set.
type KinConfig struct {
	CloseAt       int                 `yaml:"close_at"`      // attachment from which a Figure counts as close
	Floor         int                 `yaml:"floor"`         // silence does not take attachment below this
	SilenceAfter  int                 `yaml:"silence_after"` // years without contact before silence costs attachment
	Roles         map[string]KinRole  `yaml:"roles"`
	Focus         map[string]KinFocus `yaml:"focus"`
	BestFriend    BestFriendConfig    `yaml:"best_friend"`
	FriendPartner FriendPartnerConfig `yaml:"friend_partner"`
	Grief         GriefConfig         `yaml:"grief"`
	Remembrance   RemembranceConfig   `yaml:"remembrance"`
	Twins         KinTwins            `yaml:"twins"`
	Names         KinNames            `yaml:"names"`
	// Illness lets a Figure's death come after a last illness instead of without warning (optional).
	Illness *FigureIllness `yaml:"illness"`
	// Friends caps the friends a Life keeps (ADR 0023); zero Max keeps every friend.
	Friends KinFriends `yaml:"friends"`
	// DeathCards plans a card for the year after a Figure of the role dies (the spouse: widowhood), so the Life's
	// state follows the death instead of waiting for a random draw (2026-11-30 playtest: widowhood came 20 years
	// late; a measure found 18% of widowed Lives never met the card).
	DeathCards map[string]string `yaml:"death_cards"`
}

// KinFriends is life.yml `figures.kin.friends`: a new friend past Max turns the faintest friend into an old friend,
// and so does FadeAfter years without contact at the floor of attachment.
type KinFriends struct {
	Max       int `yaml:"max"`
	FadeAfter int `yaml:"fade_after"`
}

// FigureIllness is life.yml `figures.kin.illness`: when the yearly death draw takes a Figure, a share of those
// deaths (by the Figure's age) becomes a last illness instead, and the Figure dies one of Years later. The Life is
// told when the illness begins (Onset, or OnsetAs for the role), cards read `kin.ill.<role>`, and the grief at the
// death is multiplied by GriefMult, since the loss was seen coming.
type FigureIllness struct {
	Shares    []FigureIllnessShare `yaml:"shares"` // ascending by from_age; the last row at or below the age applies
	Years     []int                `yaml:"years"`  // years from the onset to the death, one drawn
	GriefMult float64              `yaml:"grief_mult"`
	Onset     string               `yaml:"onset"`    // the line when the illness begins; {name} is replaced
	OnsetAs   map[string]string    `yaml:"onset_as"` // per role; a role without one uses Onset
}

// FigureIllnessShare is the share of the deaths of Figures from FromAge on that come after a last illness.
type FigureIllnessShare struct {
	FromAge int     `yaml:"from_age"`
	Share   float64 `yaml:"share"`
}

// ShareAt is the share of deaths at age that come after a last illness.
func (f *FigureIllness) ShareAt(age int) float64 {
	share := 0.0
	for _, r := range f.Shares {
		if age >= r.FromAge {
			share = r.Share
		}
	}
	return share
}

// KinEnv is the `kin` map of Env: who the Life is close to and who it is estranged from, by role (and "parent" for
// mother and father together).
type KinEnv struct {
	Close     map[string]int `expr:"close"`     // living Figures at CloseAt or more
	Estranged map[string]int `expr:"estranged"` // living Figures the Life has turned away from
	Friend    int            `expr:"friend"`    // close friends who could become a partner now
	Best      int            `expr:"best"`      // living best friends
	Ill       map[string]int `expr:"ill"`       // living Figures in their last illness (figures.kin.illness)
	Baby      int            `expr:"baby"`      // living brothers and sisters aged two or less (a new baby at home)
	// Eldest is the age of the eldest living child (-1 without one): a first school day, a child moving out or
	// grandchildren read it rather than the parent's age (2026-11-30 playtest: a child of one went to school).
	Eldest int `expr:"eldest"`
	// Youngest is the age of the youngest living child (-1 without one): a first word, a first step or a child's
	// sickness need a small child, not any child (2026-12-03 playtest: a first word at six).
	Youngest int `expr:"youngest"`
}

// KinHook is the `kin` hook of an outcome or a Moment: it changes the attachment of the closest living Figure of a role.
type KinHook struct {
	Role string `yaml:"role"` // a Figure role, or "parent" for the mother and the father
	// Bond is added to the attachment; a gain does nothing for a Figure the Life is estranged from.
	Bond int `yaml:"bond"`
	// Estrange turns the Figure away: no closeness gain counts until a Reconcile.
	Estrange  bool `yaml:"estrange"`
	Reconcile bool `yaml:"reconcile"`
}

// KinParent is the pseudo role of a KinHook that stands for the mother and the father.
const KinParent = "parent"

// Roles returns the Figure roles the hook targets.
func (h KinHook) Roles() []string {
	if h.Role == KinParent {
		return []string{RoleMother, RoleFather}
	}
	return []string{h.Role}
}

func (b *Bundle) checkKinHooks(where string, hooks []KinHook) []error {
	var errs []error
	for i, h := range hooks {
		if h.Role != KinParent && !slices.Contains(Roles, h.Role) {
			errs = append(errs, fmt.Errorf("%s: kin[%d] has unknown role %q", where, i, h.Role))
		}
		if h.Bond < -100 || h.Bond > 100 || (h.Bond == 0 && !h.Estrange && !h.Reconcile) {
			errs = append(errs, fmt.Errorf("%s: kin[%d] needs a bond within [-100,100], estrange or reconcile", where, i))
		}
		if h.Estrange && h.Reconcile {
			errs = append(errs, fmt.Errorf("%s: kin[%d] cannot both estrange and reconcile", where, i))
		}
	}
	return errs
}

func (b *Bundle) checkKin(k *KinConfig, bad func(string, ...any)) {
	if k.CloseAt == 0 && len(k.Roles) == 0 {
		return // not configured
	}
	if k.CloseAt < 1 || k.CloseAt > 100 || k.Floor < 0 || k.Floor > 100 || k.SilenceAfter < 0 {
		bad("figures.kin: close_at, floor and silence_after are out of range")
	}
	for role, r := range k.Roles {
		if !slices.Contains(Roles, role) || r.Shared < 0 || r.Silence < 0 || !slices.Contains([]string{"", "home", "always", "child"}, r.Roof) {
			bad("figures.kin.roles[%s] is invalid", role)
		}
	}
	for id, f := range k.Focus {
		if !b.HasFocusID(id) || f.Gain < 0 || len(f.Roles) == 0 {
			bad("figures.kin.focus[%s] is invalid", id)
		}
		for _, r := range f.Roles {
			if !slices.Contains(Roles, r) {
				bad("figures.kin.focus[%s] has unknown role %q", id, r)
			}
		}
	}
	bf := k.BestFriend
	if bf.MinAttachment < 1 || bf.MinAttachment > 100 || (bf.Fact != "" && b.Fact(bf.Fact) == nil) {
		bad("figures.kin.best_friend: min_attachment or fact is invalid")
	}
	for _, s := range bf.Stages {
		if s.ID == "" || len(s.Ages) != 2 || s.Ages[0] > s.Ages[1] || !strings.Contains(s.Text, "{name}") {
			bad("figures.kin.best_friend.stages[%s] needs an id, [min,max] ages and a {name} placeholder", s.ID)
		}
	}
	fp := k.FriendPartner
	if fp.MinAge < 14 || fp.AgeGap < 0 || fp.Bonus < 0 || fp.Bonus > 100 {
		bad("figures.kin.friend_partner is invalid")
	}
	g := k.Grief
	if g.AttachmentDiv < 1 || g.YearsDiv < 1 || g.Max < 1 || g.MinAttachment < 0 || g.BestFriendMult < 0 || g.LongLifeMult < 0 ||
		g.RelationsShare < 0 || g.RelationsShare > 1 || len(g.Weights) == 0 {
		bad("figures.kin.grief is invalid")
	}
	for role, id := range g.Facts {
		if f := b.Fact(id); f == nil || len(f.Values) != 0 || role == "" {
			bad("figures.kin.grief.facts[%s]: %q must be a declared flag fact", role, id)
		}
	}
	for role, w := range g.Weights {
		if role != "default" && !slices.Contains(Roles, role) || w < 0 {
			bad("figures.kin.grief.weights[%s] is invalid", role)
		}
	}
	if il := k.Illness; il != nil {
		if len(il.Shares) == 0 || len(il.Years) == 0 || il.GriefMult < 0 || il.GriefMult > 1 || !strings.Contains(il.Onset, "{name}") {
			bad("figures.kin.illness needs shares, years, a grief_mult in [0,1] and an onset line with {name}")
		}
		for i, r := range il.Shares {
			if r.Share < 0 || r.Share > 1 || r.FromAge < 0 || i > 0 && r.FromAge <= il.Shares[i-1].FromAge {
				bad("figures.kin.illness.shares[%d] is invalid (share in [0,1], from_age ascending)", i)
			}
		}
		for _, y := range il.Years {
			if y < 1 || y > 5 {
				bad("figures.kin.illness.years: %d is outside [1,5]", y)
			}
		}
		for role, t := range il.OnsetAs {
			if !slices.Contains(Roles, role) || !strings.Contains(t, "{name}") {
				bad("figures.kin.illness.onset_as[%s] needs a known role and a {name} placeholder", role)
			}
		}
	}
	rm := k.Remembrance
	for _, y := range rm.Years {
		if y < 1 || y > 5 {
			bad("figures.kin.remembrance.years: %d is outside [1,5]", y)
		}
	}
	for i, l := range rm.Lines {
		if len(l.Roles) == 0 || len(l.Years) == 0 || !strings.Contains(l.Text, "{name}") {
			bad("figures.kin.remembrance.lines[%d] needs roles, years and a {name} placeholder", i)
		}
		for _, r := range l.Roles {
			if !slices.Contains(Roles, r) {
				bad("figures.kin.remembrance.lines[%d] has unknown role %q", i, r)
			}
		}
		for _, t := range l.Territories {
			if b.World.Territory(t) == nil {
				bad("figures.kin.remembrance.lines[%d] has unknown Territory %q", i, t)
			}
		}
	}
	if len(rm.Years) > 0 && len(rm.Lines) == 0 {
		bad("figures.kin.remembrance has years but no lines")
	}
	if k.Twins.Rate < 0 || k.Twins.Rate > 0.1 || k.Names.Retries < 0 || k.Names.NearMinLen < 0 {
		bad("figures.kin: twins.rate or names is out of range")
	}
}

// RemembranceFor returns the lines that fit a role, an offset and a Territory.
func (r RemembranceConfig) RemembranceFor(role string, years int, territory string) []RemembranceLine {
	var out []RemembranceLine
	for _, l := range r.Lines {
		if slices.Contains(l.Roles, role) && slices.Contains(l.Years, years) && (len(l.Territories) == 0 || slices.Contains(l.Territories, territory)) {
			out = append(out, l)
		}
	}
	return out
}

// Unplanned is the unintended pregnancy (life.yml figures.unplanned, ADR 0037): each year a Life with a co-parent of
// child-bearing age draws Chance of the latest row of its Territory at or before the year (a Territory without
// rows keeps child_chance/child_chance_modern), times ChildfreeMult once the couple chose to live without
// children (contraception fails too). A hit plans Event, the card where the player decides.
type Unplanned struct {
	Event         string          `yaml:"event"`
	ChildfreeMult float64         `yaml:"childfree_mult"`
	Rates         []UnplannedRate `yaml:"rates"`
}

// UnplannedRate is the yearly chance of an unintended pregnancy in Territory from the year From.
type UnplannedRate struct {
	Territory string  `yaml:"territory"`
	From      int     `yaml:"from_year"`
	Chance    float64 `yaml:"chance"`
	Note      string  `yaml:"note"`
}

// ChanceIn is the yearly chance in territory and year, and false when the Territory has no row by then.
func (u *Unplanned) ChanceIn(territory string, year int) (float64, bool) {
	chance, ok := 0.0, false
	for _, r := range u.Rates {
		if r.Territory == territory && r.From <= year {
			chance, ok = r.Chance, true
		}
	}
	return chance, ok
}
