package engine

import (
	"math/rand/v2"
	"strconv"
	"strings"

	"cestlavie/server/content"
)

// afterMomentStream seeds the Afterlife Moment stream's own draw. Like the Life's, it never touches the
// Afterlife's main RNG, so the Afterlife event stream does not depend on how many Moments were drawn.
const afterMomentStream = 0x7a31d5c0e9b8426f

// lineageNews is one thing the living world did in the year just run, kept so the ledger can tell it.
type lineageNews struct {
	kind     string // "born", "married" or "died"
	name     string
	blessing int // the Soul's blessing (+) or haunting (-) on a Figure that died
}

// realmYear is the year the Soul is living in its current Realm (1 in the year it arrives).
func (a *Afterlife) realmYear() int { return a.year - a.realmSince }

// ledgerLines are the passive lines of the Afterlife year: the Realm milestone, then the drawn Moments.
// The lines of the living world (offerings and news) come from lineageYear.
func (a *Afterlife) ledgerLines() []Entry {
	var out []Entry
	if m := a.c.Afterlife.Cycle.Ledger.RealmYears; m.Text != "" {
		for _, y := range m.Years {
			if y == a.realmYear() {
				text := strings.NewReplacer("{noi}", a.realm.Name, "{years}", strconv.Itoa(y)).Replace(m.Text)
				out = append(out, Entry{EventID: "realm_years", Text: text, Kind: KindSystem, Tone: content.TonePlain})
			}
		}
	}
	return append(out, a.drawMoments()...)
}

// drawMoments draws the year's Afterlife Moments: how many comes from cycle.yml (ledger.per_year), then that
// many distinct eligible cards by weight, each applied as a small nudge to the Realm's stats. A single Moment
// never comes back; a repeatable one waits out its cooldown. Fewer eligible cards means fewer lines, never a failure.
func (a *Afterlife) drawMoments() []Entry {
	cfg := a.c.Afterlife.Cycle.Ledger.PerYear
	if len(cfg) == 0 || len(a.c.AfterlifeMoments) == 0 {
		return nil
	}
	rng := rand.New(rand.NewPCG(a.seed^afterMomentStream, uint64(a.year)+afterMomentStream))
	var total float64
	for _, w := range cfg {
		total += w
	}
	k, r := len(cfg)-1, rng.Float64()*total
	for i, w := range cfg {
		if r < w {
			k = i
			break
		}
		r -= w
	}
	env := a.env()
	var cands []*content.AfterlifeMoment
	for _, m := range a.c.AfterlifeMoments {
		if !m.Ready(a.momentLast[m.ID], a.year, a.c.Afterlife.Cycle.Ledger.RecycleAfter) || !m.InRealm(a.realm.ID) || !m.InYears(a.realmYear()) {
			continue
		}
		if ok, err := m.Eligible(env); err != nil || !ok {
			continue
		}
		cands = append(cands, m)
	}
	var out []Entry
	for ; k > 0 && len(cands) > 0; k-- {
		var sum float64
		for _, m := range cands {
			sum += a.seenWeight(m.ID, m.Weight)
		}
		pick, x := len(cands)-1, rng.Float64()*sum
		for i, m := range cands {
			w := a.seenWeight(m.ID, m.Weight)
			if x < w {
				pick = i
				break
			}
			x -= w
		}
		m := cands[pick]
		cands = append(cands[:pick:pick], cands[pick+1:]...)
		if a.momentLast == nil {
			a.momentLast = map[string]int{}
		}
		a.momentLast[m.ID] = a.year
		e := a.applyMoment(m, rng.Float64() < effectChance(a.c.Afterlife.Cycle.Ledger.EffectChance))
		out = append(out, e)
	}
	return out
}

// effectChance reads the configured chance; unset means the nudges always apply.
func effectChance(c float64) float64 {
	if c == 0 {
		return 1
	}
	return c
}

// applyMoment applies a Moment's nudges. The Cosmology's vital stat is never taken below 1 by a Moment: only
// the event cards and the Pursuits can end a Soul.
func (a *Afterlife) applyMoment(m *content.AfterlifeMoment, nudge bool) Entry {
	e := Entry{EventID: m.ID, Text: m.Text, Kind: KindMoment, Tone: m.Tone}
	if !nudge {
		return e
	}
	for _, s := range sortedKeys(m.Effects) {
		d := m.Effects[s]
		if s == a.cosmo.Vital {
			d = max(d, 1-a.stats[s])
		}
		if _, ok := a.stats[s]; !ok || d == 0 {
			continue
		}
		before := a.stats[s]
		a.apply(s, d)
		if got := a.stats[s] - before; got != 0 {
			e.Effects = append(e.Effects, Effect{Stat: s, Delta: got})
		}
	}
	return e
}

// livingLines tells what the living world did this year: the offerings and the news of descendants.
func (a *Afterlife) livingLines(gain int) []Entry {
	cfg := &a.c.Afterlife.Cycle.Ledger
	var out []Entry
	if gain > 0 && cfg.Offering != "" {
		out = append(out, Entry{EventID: "offering", Text: strings.ReplaceAll(cfg.Offering, "{n}", strconv.Itoa(gain)), Kind: KindSystem, Tone: content.ToneGood})
	}
	for _, n := range a.ly.news {
		text, tone := "", content.TonePlain
		switch {
		case n.kind == "born":
			text, tone = cfg.Born, content.ToneGood
		case n.kind == "married":
			text, tone = cfg.Married, content.ToneGood
		case n.kind == "died" && n.blessing > 0 && cfg.BlessedDied != "":
			text, tone = cfg.BlessedDied, content.ToneHard
		case n.kind == "died" && n.blessing < 0 && cfg.HauntedDied != "":
			text, tone = cfg.HauntedDied, content.ToneHard
		case n.kind == "died":
			text, tone = cfg.Died, content.ToneHard
		}
		if text != "" {
			out = append(out, Entry{EventID: "living_" + n.kind, Text: strings.ReplaceAll(text, "{name}", n.name), Kind: KindSystem, Tone: tone})
		}
	}
	return out
}
