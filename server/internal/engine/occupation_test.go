package engine_test

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// livedTo plays a Life with its first choices until it is at least age, and returns the displayed year.
func livedTo(t *testing.T, l *engine.Life, birthYear, age int) int {
	t.Helper()
	for range 2000 {
		if l.Status() == engine.Dead {
			t.Skip("the fixed-seed Life died before the age under test")
		}
		if d := l.Pending(); d != nil {
			if _, err := l.Choose(d.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if l.Year()-1-birthYear >= age {
			return l.Year() - 1
		}
		l.Advance()
	}
	t.Fatal("the Life never reached the age under test")
	return 0
}

func focusIDs(l *engine.Life) []string {
	var ids []string
	for _, o := range l.Work().FocusOptions {
		ids = append(ids, o.ID)
	}
	return ids
}

func TestFocusReplay(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	birth := engine.Birth{Year: 1860, Territory: "russia"}
	// playTo plays a Life with its first choices to age 20 (false when it dies first).
	playTo := func(seed uint64) (*engine.Life, int, bool) {
		l, err := engine.Start(c, seed, birth)
		if err != nil {
			return nil, 0, false
		}
		for range 2000 {
			if l.Status() == engine.Dead {
				return nil, 0, false
			}
			if d := l.Pending(); d != nil {
				if _, err := l.Choose(d.Choices[0].ID); err != nil {
					return nil, 0, false
				}
				continue
			}
			if l.Year()-1-birth.Year >= 20 {
				return l, l.Year() - 1, true
			}
			l.Advance()
		}
		return nil, 0, false
	}
	// pair plays the same Life twice to 20 and then one more year, once with the Health Focus and once balanced.
	pair := func(seed uint64) (l *engine.Life, at int, got, normal []engine.Year, ok bool) {
		l, at, ok = playTo(seed)
		control, controlAt, okControl := playTo(seed)
		if !ok || !okControl || controlAt != at || l.SetFocus(at, "health") != nil || control.SetFocus(at, "balanced") != nil {
			return nil, 0, nil, nil, false
		}
		return l, at, l.Advance(), control.Advance(), true
	}
	ids := func(y engine.Year) []string {
		var out []string
		for _, e := range y.Entries {
			out = append(out, e.EventID)
		}
		return out
	}
	// A seed whose year after the choice draws the same cards either way (ADR 0014): only the Focus differs.
	seed, found := seedsearch.First(1, 300, func(seed uint64) bool {
		_, _, got, normal, ok := pair(seed)
		return ok && len(got) > 0 && len(normal) > 0 && slices.Equal(ids(got[0]), ids(normal[0]))
	})
	if !found {
		t.Fatal("no seed drew the same year with and without the Health Focus")
	}
	l, at, got, normal, _ := pair(seed)
	if err := l.SetFocus(at, "study"); err == nil {
		t.Fatal("a childhood Focus must be refused at age 20")
	}
	if got[0].Year != at+1 || got[0].Work.Focus != "health" || got[0].Stats.Health != normal[0].Stats.Health+1 {
		t.Fatalf("Health Focus must take effect in the following year (seed %d: %d against %d)", seed, got[0].Stats.Health, normal[0].Stats.Health)
	}
	adult := focusIDs(l)
	if want := []string{"balanced", "work", "family-friends", "health", "self-improvement", "hobby"}; !slices.Equal(sortedCopy(adult), sortedCopy(want)) {
		t.Fatalf("an adult is offered %v, want the six adult ids %v", adult, want)
	}
	child, _ := engine.Start(c, 17, engine.Birth{Year: 1960, Territory: "russia"})
	livedTo(t, child, 1960, 8)
	for _, id := range focusIDs(child) {
		if slices.Contains([]string{"work", "self-improvement", "family-friends"}, id) {
			t.Fatalf("an 8-year-old is offered the adult Focus %q", id)
		}
	}
	if len(focusIDs(child)) < 4 {
		t.Fatalf("an 8-year-old is offered too few Focus: %v", focusIDs(child))
	}
	// "study" is conditional: its condition reads an env whose Focus is the one it is deciding (a stack overflow once).
	if err := child.SetFocus(child.Year()-1, "study"); err != nil {
		t.Fatal(err)
	}
	if got := child.Advance(); len(got) == 0 || got[0].Work.Focus != "study" {
		t.Fatal("the study Focus must shape the following year")
	}
}

func sortedCopy(s []string) []string { s = slices.Clone(s); slices.Sort(s); return s }

func TestCredentialRecognition(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	for _, tt := range []struct {
		birth int
		want  bool
	}{{2002, true}, {1862, false}} {
		l, err := engine.Start(c, 17, engine.Birth{Year: tt.birth, Territory: "russia"})
		if err != nil {
			t.Fatal(err)
		}
		for l.Year() < tt.birth+18 && l.Status() != engine.Dead {
			if l.Status() == engine.Deciding {
				if _, err := l.Choose(l.Pending().Choices[0].ID); err != nil {
					t.Fatal(err)
				}
			} else {
				_ = l.SetPursuit(l.Year(), "daily", "")
			}
		}
		_, err = l.ApplyWorkAction(engine.WorkAction(tt.birth+18, "night_school", "nursing_certificate"))
		if (err == nil) != tt.want {
			t.Fatalf("birth %d: night school error = %v, want success %v", tt.birth, err, tt.want)
		}
		if tt.want && !slices.ContainsFunc(l.Work().Credentials, func(c engine.CredentialView) bool { return c.ID == "nursing_certificate" && c.Recognised }) {
			t.Fatalf("night school should grant a recognised Credential: %+v", l.Work())
		}
	}
	t.Run("earn while choosing a job", func(t *testing.T) {
		birth := engine.Birth{Year: 1980, Territory: "russia"}
		const seed = 1
		l, err := engine.Start(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		var log []string
		for {
			l.Advance()
			d := l.Pending()
			if d == nil {
				t.Fatal("Life ended before receiving a job board")
			}
			if d.EventID == content.JobOfferID {
				break
			}
			log = append(log, d.Choices[0].ID)
			if _, err := l.Choose(d.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
		board := l.Pending()
		credential := engine.WorkAction(l.Year(), "night_school", "nursing_certificate")
		if _, err := l.ApplyWorkAction(credential); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(l.Pending(), board) {
			t.Fatal("earning a Credential changed the pending job board")
		}
		choice := board.Choices[0].ID
		if _, err := l.Choose(choice); err != nil {
			t.Fatal(err)
		}
		r, err := engine.Replay(c, seed, birth, append(log, credential, choice))
		if err != nil {
			t.Fatal(err)
		}
		if l.Occupation().ID == "" || !reflect.DeepEqual(l.Work(), r.Work()) {
			t.Fatal("the job and Credential must both survive replay")
		}
	})
}

func TestOccupationTransitions(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	p := playEmployment(t, c, employmentSeed(t, c, 1, 200))
	var startingPayRank int
	var raisedPay bool
	for _, y := range p.Years {
		if y.Work.Occupation == "" {
			continue
		}
		if startingPayRank == 0 {
			startingPayRank = y.Money.IncomeRank
		}
		raisedPay = raisedPay || y.Money.IncomeRank > startingPayRank
	}
	if !raisedPay {
		t.Fatal("rank progression did not raise pay relative to the Territory-year median")
	}
	checkJobSearch(t, c, p)
	// A Life that never paid in draws only the social pension (ADR 0034): the UK's 1908 allowance, a quarter of the
	// median at 70, against the median income of the same Life left at work. Pay-related pensions are
	// TestPensionFollowsInsuredWork.
	checkRetirement(t, c, engine.Birth{Year: 1850, Territory: "uk"}, 1920, 0.25)
	checkDirectApplication(t, c)
}

func checkDirectApplication(t *testing.T, c *content.Bundle) {
	t.Helper()
	birth := engine.Birth{Year: 1980, Territory: "russia"}
	for seed := uint64(1); seed <= 16; seed++ {
		l, err := engine.Start(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		for l.Status() != engine.Dead {
			l.Advance()
			d := l.Pending()
			if d == nil || l.Age() > 18 {
				break
			}
			if d.EventID == content.JobOfferID && l.Skills()["scholarship"] < 15 {
				if slices.ContainsFunc(l.Work().Offers, func(o engine.JobOffer) bool { return o.ID == "school_teacher" }) {
					t.Fatal("the job board offered teaching below its Skill cutoff")
				}
				entries, err := l.ApplyWorkAction(engine.WorkAction(l.Year(), "apply", "school_teacher"))
				if err != nil || len(entries) != 1 || entries[0].EventID != "job_accepted" && entries[0].EventID != "application_declined" {
					t.Fatalf("a direct application below the board cutoff must be considered: %v, %v", entries, err)
				}
				return
			}
			if _, err := l.Choose(d.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Fatal("no seeded Life reached a job board below the teaching cutoff")
}

func checkJobSearch(t *testing.T, c *content.Bundle, p employmentReplay) {
	t.Helper()
	i := slices.IndexFunc(p.Log, func(action string) bool { return strings.HasPrefix(action, "job:") })
	if i < 0 {
		t.Fatal("the employment log needs a job acceptance")
	}
	log := slices.Clone(p.Log[:i+1])
	l, err := engine.Replay(c, p.Seed, p.Birth, log)
	if err != nil {
		t.Fatal(err)
	}
	current := l.Occupation()
	search := engine.WorkAction(l.Year()-1, "search", "")
	if _, err := l.ApplyWorkAction(search); err != nil {
		t.Fatal(err)
	}
	l.Advance()
	board := l.Pending()
	offers := l.Work().Offers
	if board == nil || board.EventID != content.JobOfferID || len(offers) < 2 || len(offers) > 4 ||
		len(board.Choices) != len(offers)+1 || l.Occupation().ID != current.ID {
		t.Fatalf("search while employed should show a job board: %+v", l.Work())
	}
	r, err := engine.Replay(c, p.Seed, p.Birth, append(log, search))
	if err != nil {
		t.Fatal(err)
	}
	r.Advance()
	if !reflect.DeepEqual(r.Pending(), board) || !reflect.DeepEqual(r.Work().Offers, offers) {
		t.Fatal("choice log did not reproduce the requested job board")
	}
	if _, err := l.Choose(content.JobDeclineID); err != nil {
		t.Fatal(err)
	}
	if l.Pending() != nil || len(l.Work().Offers) != 0 || l.Occupation().ID != current.ID {
		t.Fatal("declining should clear the job board and keep the player's Occupation")
	}
}

func checkRetirement(t *testing.T, c *content.Bundle, birth engine.Birth, at int, share float64) {
	t.Helper()
	for seed := uint64(1); seed <= 24; seed++ {
		retired, err := engine.Start(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		working, err := engine.Start(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		reach := func(l *engine.Life, year int) bool {
			for l.Year() <= year && l.Status() != engine.Dead {
				if l.Status() == engine.Deciding {
					if l.Year() == year {
						return true
					}
					if _, err := l.Choose(pensionComparisonChoice(l.Pending())); err != nil {
						t.Fatal(err)
					}
				} else {
					_ = l.SetPursuit(l.Year(), "daily", "")
				}
			}
			return l.Status() != engine.Dead
		}
		if !reach(retired, at) || !reach(working, at) {
			continue
		}
		if _, err := retired.ApplyWorkAction(engine.WorkAction(at, "retire", "")); err != nil {
			t.Fatalf("%s retirement at age %d: %v", birth.Territory, at-birth.Year, err)
		}
		// Resolve the current card before observing pension income the next year.
		for _, l := range []*engine.Life{retired, working} {
			if l.Status() == engine.Deciding && l.Year() == at {
				if _, err := l.Choose(pensionComparisonChoice(l.Pending())); err != nil {
					t.Fatal(err)
				}
			}
		}
		if !reach(retired, at+1) || !reach(working, at+1) {
			continue
		}
		own := func(l *engine.Life) float64 { return l.Money().YearlyIncome - l.Money().PartnerIncome } // without a spouse's pay
		if !retired.Work().Retired || own(working) <= 0 || math.Abs(own(retired)/own(working)-share) > 1e-9 {
			t.Fatalf("%s %d: pension and ordinary income: %.2f and %.2f", birth.Territory, at+1, own(retired), own(working))
		}
		return
	}
	t.Fatalf("no seeded Life in %s lived through its first pension year", birth.Territory)
}

func pensionComparisonChoice(d *engine.Decision) string {
	if d.EventID == content.JobOfferID {
		return content.JobDeclineID
	}
	return d.Choices[0].ID
}

type employmentReplay struct {
	Seed  uint64         `json:"seed"`
	Birth engine.Birth   `json:"birth"`
	Log   []string       `json:"actions"`
	Hired []engine.Entry `json:"hired"`
	Years []engine.Year  `json:"years"`
}

// employmentBirth is the birth of the employment history: a Life of the Russian Empire hired off the land.
var employmentBirth = engine.Birth{Year: 1862, Territory: "russia"}

// employmentSeed is the lowest seed in [from, to] whose Life shows the whole employment history of playEmployment.
func employmentSeed(t *testing.T, c *content.Bundle, from, to uint64) uint64 {
	t.Helper()
	seed, ok := seedsearch.First(from, to, func(seed uint64) bool {
		_, why := employmentHistory(t, c, seed)
		return why == ""
	})
	if !ok {
		t.Fatalf("no seed in %d–%d shows a hire, a promotion with a reason and a dismissal", from, to)
	}
	return seed
}

// playEmployment plays the employment history of seed and fails when the seed does not show all of it.
func playEmployment(t *testing.T, c *content.Bundle, seed uint64) employmentReplay {
	t.Helper()
	p, why := employmentHistory(t, c, seed)
	if why != "" {
		t.Fatalf("seed %d: %s", seed, why)
	}
	return p
}

// employmentHistory plays a Life that takes a job of the land or a small shop from its first job board, rises a rank
// and loses the job to a closure card; it checks the job board and the replay on the way. The reason is empty when
// the Life showed the whole history, else it says what the seed lacked.
func employmentHistory(t *testing.T, c *content.Bundle, seed uint64) (employmentReplay, string) {
	t.Helper()
	birth := employmentBirth
	l, err := engine.Start(c, seed, birth)
	if err != nil {
		t.Fatal(err)
	}
	p := employmentReplay{Seed: seed, Birth: birth}
	var promoted, dismissed bool
	for l.Status() != engine.Dead {
		years := l.Advance()
		hiredNow := false
		for i, y := range years {
			if len(p.Hired) != 0 {
				p.Years = append(p.Years, y)
				for _, e := range y.Entries {
					promoted = promoted || e.EventID == "job_promotion" && e.Explanation != ""
					dismissed = dismissed || strings.HasSuffix(e.EventID, "work_reduction") && y.Work.Occupation == ""
				}
				if dismissed && len(y.Work.Offers) >= 2 {
					if !promoted {
						return employmentReplay{}, "the Life lost its job before experiencing a promotion with a reason"
					}
					r, err := engine.Replay(c, seed, birth, p.Log)
					if err != nil {
						t.Fatal(err)
					}
					if got := r.Advance(); len(got) <= i || !reflect.DeepEqual(got[:i+1], years[:i+1]) {
						t.Fatal("the replay did not reproduce the employment history")
					}
					return p, ""
				}
				continue
			}
			if len(y.Work.Offers) == 0 {
				continue
			}
			// Replay to the displayed year, as the RPC does while the client clock runs.
			l, err = engine.Replay(c, seed, birth, p.Log)
			if err != nil {
				t.Fatal(err)
			}
			if len(y.Work.Offers) < 2 || len(y.Work.Offers) > 4 {
				t.Fatalf("first offer count = %d, want 2–4", len(y.Work.Offers))
			}
			if _, err := l.ApplyWorkAction(engine.WorkAction(y.Year, "apply", "software_worker")); err == nil {
				t.Fatal("direct application offered work from a later era")
			}
			var job string
			for _, o := range y.Work.Offers {
				switch o.ID {
				case "field_worker", "farmhand", "herder", "orchard_worker", "dairy_worker", "carpenter", "shop_assistant", "mill_worker":
					job = o.ID
				}
				if job != "" {
					break
				}
			}
			if job == "" {
				return employmentReplay{}, fmt.Sprintf("the seed needs a job with a closure card, got %+v", y.Work.Offers)
			}
			l.Advance()
			if d := l.Pending(); d == nil || d.EventID != content.JobOfferID {
				t.Fatal("first offers must be presented as a job board")
			}
			var choice string
			for _, option := range l.Pending().Choices {
				if strings.HasSuffix(option.ID, ":"+job) {
					choice = option.ID
					break
				}
			}
			p.Hired, err = l.Choose(choice)
			if err != nil {
				t.Fatal(err)
			}
			p.Log = append(p.Log, choice)
			r, err := engine.Replay(c, seed, birth, p.Log)
			if err != nil {
				t.Fatal(err)
			}
			if got := r.Work(); got.Occupation != job || got.Rank == "" || !reflect.DeepEqual(got, l.Work()) {
				t.Fatalf("replayed employment = %+v", got)
			}
			p.Years = append(p.Years, y)
			hiredNow = true
			break
		}
		d := l.Pending()
		if d == nil {
			if hiredNow {
				continue
			}
			break
		}
		choice := d.Choices[0].ID
		if _, err := l.Choose(choice); err != nil {
			t.Fatal(err)
		}
		p.Log = append(p.Log, choice)
	}
	return employmentReplay{}, fmt.Sprintf("incomplete employment history: hired=%v promoted=%v dismissed=%v", p.Hired, promoted, dismissed)
}
