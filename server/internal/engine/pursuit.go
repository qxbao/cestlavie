package engine

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"cestlavie/server/content"
)

// PursuitInfo describes a Pursuit and whether the Life can take it now.
type PursuitInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	MinAge    int    `json:"min_age"`
	MaxAge    int    `json:"max_age"`
	Available bool   `json:"available"`
	// Summary, Matters and Group describe the Pursuit in the picker; LockedReason is empty when it is open.
	Summary      string `json:"summary"`
	Matters      string `json:"matters"`
	Group        string `json:"group"`
	LockedReason string `json:"locked_reason"`
}

// Pursuits lists every Pursuit with its availability for the Life as it stands (age, Birth
// Standing, era, Territory).
func (l *Life) Pursuits() []PursuitInfo {
	env := l.env()
	var boxed any = env // boxed once for every Pursuit
	out := make([]PursuitInfo, 0, len(l.c.Pursuits))
	for _, p := range l.c.Pursuits {
		ok := p.AvailableBoxed(env.Age, boxed)
		out = append(out, PursuitInfo{
			ID: p.ID, Name: p.Name, MinAge: p.MinAge, MaxAge: p.MaxAge, Available: ok,
			Summary: p.Summary, Matters: p.Matters, Group: p.Group, LockedReason: p.LockedReasonFor(env, ok),
		})
	}
	return out
}

// Pursuit returns the ids of the main and the secondary Pursuit ("" if none).
func (l *Life) Pursuit() (main, second string) { return l.main, l.second }

// PursuitAction is the action-log entry of a Pursuit change made while the client displays
// `year`; it takes effect from the next year. Replay and the RPC store it next to the choices.
func PursuitAction(year int, main, second string) string {
	return fmt.Sprintf("pursuit:%d:%s:%s", year, main, second)
}

func parsePursuitAction(a string) (year int, main, second string, ok bool) {
	parts := strings.Split(a, ":")
	if len(parts) != 4 || parts[0] != "pursuit" {
		return 0, "", "", false
	}
	y, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, "", "", false
	}
	return y, parts[2], parts[3], true
}

// SetPursuit changes the main and secondary Pursuit ("" = none) while the player is looking at
// `year`: the Life is simulated through that year and the change applies from the next one. An
// unavailable Pursuit (age, Birth Standing, era, Territory) is rejected. A pending decision card
// at `year` stays pending.
func (l *Life) SetPursuit(year int, main, second string) error {
	if l.investment.decision != nil {
		return fmt.Errorf("the investment card is still pending")
	}
	if l.status == Dead {
		return fmt.Errorf("the Life has ended")
	}
	if year < l.year-1 {
		return fmt.Errorf("year %d is already behind the Life (now %d)", year, l.year)
	}
	for l.status == Running && l.year <= year {
		l.step()
	}
	switch {
	case l.status == Dead:
		return fmt.Errorf("the Life ended before %d", year)
	case l.status == Deciding && l.year < year:
		return fmt.Errorf("a decision card at %d must be answered first", l.year)
	}
	env := l.env()
	pm := l.c.Pursuit(main)
	if pm == nil || !pm.Available(env) {
		return fmt.Errorf("Pursuit %q is not available", main)
	}
	if second != "" {
		ps := l.c.Pursuit(second)
		if ps == nil || !ps.Available(env) || second == main {
			return fmt.Errorf("Pursuit %q is not available as the secondary", second)
		}
	}
	l.main, l.second = main, second
	return nil
}

// yearly runs the year-by-year growth that is not an event: the Pursuits' growth and chance
// meetings, Heat cooling and the roster of Figures.
func (l *Life) yearly() (entries []Entry, childBorn bool) {
	var out []Entry
	// A Pursuit the Life has aged or moved out of is dropped back to the default.
	env := l.env()
	if p := l.c.Pursuit(l.main); p == nil || !p.Available(env) && !l.officeKeeps(p, env) {
		l.main = l.c.DefaultPursuit().ID
		if p != nil { // say so: the player chose that way and should know it has closed
			out = append(out, Entry{EventID: "pursuit_lapsed", Kind: KindSystem, Tone: content.TonePlain,
				Text: "Hướng đi " + p.Name + " đã khép lại với bạn. Từ nay bạn sống " + strings.ToLower(l.c.DefaultPursuit().Name) + "."})
		}
	}
	if p := l.c.Pursuit(l.second); l.second != "" && (p == nil || !p.Available(env) || l.second == l.main) {
		l.second = ""
	}

	out = append(out, l.pursue(l.c.Pursuit(l.main))...)
	if l.second != "" && l.year%2 == 0 { // the secondary Pursuit grows at half rate
		out = append(out, l.pursue(l.c.Pursuit(l.second))...)
	}
	l.apply(content.StatHeat, -l.c.Life.HeatCooling)
	figures, childBorn := l.ageFigures()
	return append(out, figures...), childBorn
}

// officeKeeps reports whether an Office the Life holds keeps its aspirant Pursuit open past the Pursuit's age: a
// Politburo member of 66 or a colonel of 56 is still on that road (2026-11-30 playtest: "Đường công danh đã khép
// lại" under a sitting Politburo member).
func (l *Life) officeKeeps(p *content.Pursuit, env content.Env) bool {
	if !l.office.held() || l.c.Offices == nil || !slices.Contains(l.c.Offices.Rules.Aspirants, p.ID) || env.Age <= p.MaxAge {
		return false
	}
	env.Age = p.MaxAge
	return p.Available(env)
}

// pursue applies one year of a Pursuit: stats, Skills and chance meetings.
func (l *Life) pursue(p *content.Pursuit) []Entry {
	jailed := l.confinement() == content.FactInPrison
	for _, s := range sortedKeys(p.Growth.Stats) {
		if jailed && s == content.StatHeat && p.Growth.Stats[s] > 0 { // a cell earns no Hiềm nghi of the street
			continue // (2026-12-02 playtest: a gang boss's Hiềm nghi climbed 68 to 82 through a four-year sentence)
		}
		l.apply(s, p.Growth.Stats[s])
	}
	for _, s := range sortedKeys(p.Growth.Skills) {
		l.growSkill(s, p.Growth.Skills[s])
	}
	var out []Entry
	for _, m := range p.Meets {
		if l.rng.Float64() >= m.Chance {
			continue
		}
		if f := l.meet(m.Role, 0, 0); f != nil {
			out = append(out, Entry{EventID: "figure_meet", Text: l.c.Life.Figures.Texts.MeetLine(f.Role, f.Name)})
		}
	}
	return out
}

// openPursuits lists the ids of the Pursuits the Life can take in its current year.
func (l *Life) openPursuits() []string {
	env := l.env()
	var out []string
	for _, p := range l.c.Pursuits {
		if p.Available(env) {
			out = append(out, p.ID)
		}
	}
	return out
}
