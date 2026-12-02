package engine

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"

	"cestlavie/server/content"
)

// Entry kinds (Entry.Kind): the stream a ledger line comes from. A card's line has the empty kind.
const (
	KindEvent  = "event"
	KindMoment = "moment"
	KindSystem = "system"
)

// momentStream seeds the Moment stream's own draw. It never touches the Life's main RNG, so the pacing and
// the outcomes of decision cards do not depend on how many Moments were drawn (only on what they nudged).
const momentStream = 0x5e6c1b3f9a47d2c5

// drawMoments draws the year's Moments: how many comes from content/life.yml (moments.per_year), then that many
// distinct eligible cards by weight, each applied as a tiny nudge. A single Moment never comes back; a repeatable
// one (once: false) waits out its cooldown. When fewer cards are eligible than drawn, the year gets fewer.
func (l *Life) drawMoments(age int, otherLines int) []Entry {
	cfg := l.c.Life.Moments
	if cfg == nil || len(l.c.Moments) == 0 {
		return nil
	}
	rng := l.workRand(l.year, momentStream)
	var total float64
	for _, w := range cfg.PerYear {
		total += w
	}
	k, r := len(cfg.PerYear)-1, rng.Float64()*total
	for i, w := range cfg.PerYear {
		if r < w {
			k = i
			break
		}
		r -= w
	}
	if k == 0 {
		return nil
	}
	k = min(k, l.busyMomentCap(otherLines))
	sig := l.stateSignature()
	var env any = l.env() // boxed once for the whole scan
	place := l.confinement()
	cands := make([]*content.Moment, 0, 256)
	for _, m := range l.c.Moments {
		// The cheap field checks come before the map lookup of the last draw.
		if !m.InAges(age) || !m.InBucket(l.terr.ID, l.year) || !m.ForOrigin(l.origin.Territory) || !m.DrawableIn(place) || l.skipHeavy(m.Heavy) || !m.Ready(l.momentLast[m.ID], l.year) {
			continue
		}
		if !m.Single() && l.momentLast[m.ID] != 0 && l.repeatOnChange() && l.momentSig[m.ID] == sig {
			continue // told before and nothing has changed since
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
			sum += l.seenWeight(m.ID, m.Weight)
		}
		pick, x := len(cands)-1, rng.Float64()*sum
		for i, m := range cands {
			w := l.seenWeight(m.ID, m.Weight)
			if x < w {
				pick = i
				break
			}
			x -= w
		}
		m := cands[pick]
		cands = slices.Delete(cands, pick, pick+1)
		if l.momentLast == nil {
			l.momentLast = map[string]int{}
		}
		l.momentLast[m.ID] = l.year
		if l.momentSig == nil {
			l.momentSig = map[string]string{}
		}
		l.momentSig[m.ID] = sig
		out = append(out, l.applyMoment(m))
	}
	return out
}

func (l *Life) applyMoment(m *content.Moment) Entry {
	e := Entry{EventID: m.ID, Text: m.Text, Kind: KindMoment, Tone: m.Tone, Heavy: m.Heavy}
	for _, s := range content.MomentStats {
		if d := m.Effects.Stat(s); d != 0 {
			l.apply(s, d)
			e.Effects = append(e.Effects, Effect{Stat: s, Delta: d})
		}
	}
	if m.Effects.Money != 0 {
		e.MoneyChange = m.Effects.Money * l.market.medianIncome
		l.changeMoney(e.MoneyChange)
	}
	l.setFacts(m.Facts)
	l.hookKin(m.Kin)
	l.earnImprint(m.Imprint)
	e.Text = l.fillFamilyNames(e.Text)
	return e
}

// systemLines builds the year's lines from data the engine holds: the birth cohort's survival and the
// sourced statistics of the Territory–year at life-stage ages. The Vietnamese templates are content.
func (l *Life) systemLines(age int) []Entry {
	cfg := l.c.Life.SystemLines
	if cfg == nil {
		return nil
	}
	var out []Entry
	if cfg.Cohort.Text != "" && slices.Contains(cfg.Cohort.Ages, age) {
		if t := l.c.World.Territory(l.origin.Territory); t != nil && age <= content.MaxAge {
			pct := int(math.Round(100 * t.CohortSurvival(l.birthYear)[age]))
			text := strings.NewReplacer("{territory}", t.NameAt(l.birthYear), "{pct}", fmt.Sprint(max(1, min(99, pct)))).Replace(cfg.Cohort.Text)
			out = append(out, Entry{EventID: "cohort_survival", Text: text, Kind: KindSystem, Tone: content.TonePlain})
		}
	}
	at := l.terr.At(l.year)
	for _, s := range cfg.Stats {
		if !slices.Contains(s.Ages, age) {
			continue
		}
		var value, src string
		switch s.Metric {
		case content.MetricLifeExpectancy:
			value, src = fmt.Sprintf("%.0f", at.E0), at.FactSources.LifeExpectancy
		case content.MetricGDP:
			value, src = strings.Replace(fmt.Sprintf("%.1f", at.GDP/1000), ".", ",", 1), at.FactSources.GDPPerCapita
		case content.MetricUrban:
			value, src = fmt.Sprintf("%.0f", at.UrbanShare*100), at.FactSources.UrbanShare
		}
		source := src
		if known, ok := l.c.World.Sources[src]; ok {
			source = known.Name
		}
		text := strings.NewReplacer("{territory}", l.terr.NameAt(l.year), "{year}", fmt.Sprint(l.year), "{value}", value).Replace(s.Text)
		out = append(out, Entry{EventID: "stat_" + s.ID, Text: text, Kind: KindSystem, Tone: content.TonePlain, Source: source})
	}
	out = append(out, l.occupationLine(cfg)...)
	out = append(out, l.figureLines(cfg)...)
	return append(out, l.moneyLines(cfg, age)...)
}

// lowerFirst lowers the first letter of a name used inside a sentence.
func lowerFirst(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToLower(r[0])
	}
	return string(r)
}

// occupationLine marks the years held in the current Occupation ({job}, {rank} and {years}).
func (l *Life) occupationLine(cfg *content.SystemLines) []Entry {
	job := l.work.job
	if job == nil || l.work.retired || cfg.Occupation.Text == "" {
		return nil
	}
	years := l.year - l.work.hired // full years: a job taken last year reads "1 năm" now, not 2
	if !slices.Contains(cfg.Occupation.Years, years) {
		return nil
	}
	rank := job.Ranks[l.work.rank].Name
	if l.office.held() { // the Office is the post the Life holds now, above the Occupation's rank
		rank = l.officeTitle()
	}
	text := strings.NewReplacer("{job}", lowerFirst(job.Name), "{rank}", lowerFirst(rank),
		"{years}", fmt.Sprint(years)).Replace(cfg.Occupation.Text)
	return []Entry{{EventID: "occupation_years", Text: text, Kind: KindSystem, Tone: content.TonePlain}}
}

// figureLines marks the ages the people around the Life reach ({name} and {age}); the roster ages them
// before the year's lines are built.
func (l *Life) figureLines(cfg *content.SystemLines) []Entry {
	var out []Entry
	for _, f := range l.figures {
		if !f.Alive {
			continue
		}
		for _, line := range cfg.Figures {
			if slices.Contains(line.Roles, f.Role) && slices.Contains(line.Ages, f.Age) {
				text := strings.NewReplacer("{name}", f.Name, "{age}", fmt.Sprint(f.Age)).Replace(line.Text)
				out = append(out, Entry{EventID: "figure_age", Text: text, Kind: KindSystem, Tone: content.TonePlain})
			}
		}
	}
	return out
}

// moneyLines marks the first savings, a cleared debt and the multiples of the median yearly income the net worth
// reaches. Each is shown once (the debt one at every clearing); the flags live in the Life's used set.
func (l *Life) moneyLines(cfg *content.SystemLines, age int) []Entry {
	m := cfg.Money
	if age < m.FromAge {
		return nil
	}
	var out []Entry
	line := func(id, text string, tone string) {
		out = append(out, Entry{EventID: id, Text: text, Kind: KindSystem, Tone: tone})
	}
	if m.DebtCleared != "" {
		switch inDebt := l.used["ms:in_debt"]; {
		case l.money.Debt > 0 && !inDebt:
			l.used["ms:in_debt"] = true
		case l.money.Debt == 0 && inDebt:
			delete(l.used, "ms:in_debt")
			line("money_debt_cleared", m.DebtCleared, content.ToneGood)
		}
	}
	if m.FirstSavings != "" && l.money.Savings > 0 && !l.used["ms:first_savings"] {
		l.used["ms:first_savings"] = true
		line("money_first_savings", m.FirstSavings, content.ToneGood)
	}
	if m.NetWorth.Text != "" && l.market.medianIncome > 0 {
		reached := 0
		for _, n := range m.NetWorth.Years { // the highest multiple newly reached is the one told
			key := "ms:net_worth:" + fmt.Sprint(n)
			if l.money.NetWorth >= float64(n)*l.market.medianIncome && !l.used[key] {
				l.used[key] = true
				reached = max(reached, n)
			}
		}
		if reached > 0 {
			line("money_net_worth", strings.ReplaceAll(m.NetWorth.Text, "{n}", fmt.Sprint(reached)), content.ToneGood)
		}
	}
	return out
}
