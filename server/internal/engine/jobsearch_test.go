package engine_test

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// jobSearchContent is the shipped content with the job-search odds pinned by the fixture: a search that never
// succeeds (fail) or one every modifier helps (succeed), so the test checks the flow, not a draw.
func jobSearchContent(t *testing.T, succeed bool) *content.Bundle {
	t.Helper()
	files := shippedContent(t)
	raw := string(files["occupations.yml"].Data)
	head, search, ok := strings.Cut(raw, "\njob_search:\n")
	if !ok {
		t.Fatal("occupations.yml has no job_search block")
	}
	if succeed {
		search = strings.ReplaceAll(strings.Replace(search, "base: 0.78", "base: 1", 1), "mult: 0.", "mult: 1.")
	} else {
		search = strings.Replace(search, "base: 0.78", "base: 0.000001", 1)
	}
	files["occupations.yml"] = &fstest.MapFile{Data: []byte(head + "\njob_search:\n" + search)}
	c, err := content.Load(files)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// adultLife plays seed with the first answer of every card up to 25; nil when the Life died or, with employed,
// holds no Occupation then.
func adultLife(t *testing.T, c *content.Bundle, seed uint64, employed bool) *engine.Life {
	t.Helper()
	birth := engine.Birth{Year: 1990, Territory: "usa"}
	l, err := engine.Start(c, seed, birth)
	if err != nil {
		t.Fatal(err)
	}
	for l.Status() != engine.Dead && (l.Pending() != nil || l.Year()-1-birth.Year < 25) {
		if d := l.Pending(); d != nil {
			if _, err := l.Choose(d.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
			continue
		}
		l.Advance()
	}
	if l.Status() != engine.Running || employed && l.Occupation().ID == "" {
		return nil
	}
	return l
}

// search starts a job search at the displayed year, checks it is once a year in both places, and plays the next
// year.
func search(t *testing.T, c *content.Bundle, l *engine.Life) engine.Year {
	t.Helper()
	at := l.Year() - 1
	entries, err := l.ApplyWorkAction(engine.WorkAction(at, "search", ""))
	if err != nil || len(entries) != 1 || entries[0].Text != c.JobSearch.StartText {
		t.Fatalf("a search must write its line at once: %v, %v", entries, err)
	}
	if !l.Work().Searched {
		t.Fatal("the Work view must show the year's search as done")
	}
	if !slices.ContainsFunc(l.Investments().Options, func(o engine.SpendOption) bool { return o.JobSearch && o.Taken && !o.Affordable }) {
		t.Fatal("the job-search spend row must show as taken the same year")
	}
	if _, err := l.ApplyWorkAction(engine.WorkAction(at, "search", "")); err == nil {
		t.Fatal("a second search in the same year must be refused")
	}
	for _, y := range l.Advance() {
		if y.Year == at+1 {
			return y
		}
	}
	t.Fatal("the year after the search was not played")
	return engine.Year{}
}

func TestJobSearch(t *testing.T) {
	t.Parallel()
	t.Run("a failed search names its reason the next year", func(t *testing.T) {
		t.Parallel()
		c := jobSearchContent(t, false)
		var l *engine.Life
		for seed := uint64(1); l == nil && seed <= 30; seed++ {
			l = adultLife(t, c, seed, false)
		}
		if l == nil {
			t.Fatal("no seeded Life reached 25")
		}
		y := search(t, c, l)
		i := slices.IndexFunc(y.Entries, func(e engine.Entry) bool { return e.EventID == "job_search_failed" })
		if i < 0 || y.Decision != nil && y.Decision.EventID == content.JobOfferID {
			t.Fatalf("a search that cannot succeed must bring one failure line and no board: %+v", y.Entries)
		}
		reasons := []string{c.JobSearch.FailWhy}
		for _, od := range c.JobSearch.Odds {
			reasons = append(reasons, od.Why)
		}
		if !slices.ContainsFunc(reasons, func(why string) bool { return strings.Contains(y.Entries[i].Text, why) }) {
			t.Fatalf("the failure line must name a reason: %q", y.Entries[i].Text)
		}
	})
	t.Run("an employed Life is offered no big pay cut, and a better job first", func(t *testing.T) {
		t.Parallel()
		c := jobSearchContent(t, true)
		// The lowest seed whose employed Life finds a board: others find nothing better than their own job, which
		// the search reports as its reason.
		for seed := uint64(1); seed <= 30; seed++ {
			l := adultLife(t, c, seed, true)
			if l == nil {
				continue
			}
			held := l.Occupation()
			rank := slices.IndexFunc(c.Occupation(held.ID).Ranks, func(r content.OccupationRank) bool { return r.ID == held.Rank })
			y := search(t, c, l)
			if y.Decision == nil || y.Decision.EventID != content.JobOfferID {
				if !slices.ContainsFunc(y.Entries, func(e engine.Entry) bool { return strings.Contains(e.Text, c.JobSearch.NoBetterWhy) }) {
					t.Fatalf("a search that cannot fail brings the board or says nothing pays more: %+v", y.Entries)
				}
				continue
			}
			// occupations.yml job_search: min_raise 0.05, max_cut 0.1.
			better := func(o *engine.JobOffer) bool { return o.PayChange >= 5 || o.Rank > rank }
			for i, choice := range y.Decision.Choices[:len(y.Decision.Choices)-1] {
				o := choice.Offer
				if o == nil || o.Reason == "" || o.RankName == "" || o.Pay <= 0 || !o.Compared {
					t.Fatalf("an offer must show its rank, pay, change and reason: %+v", choice)
				}
				if o.PayChange < -10 && o.Rank <= rank {
					t.Fatalf("an employed Life must not be offered more than 10%% less at the same rank: %+v", o)
				}
				if i > 0 && better(o) && !better(y.Decision.Choices[0].Offer) {
					t.Fatalf("a better offer must lead the board: %+v", y.Decision.Choices)
				}
			}
			return
		}
		t.Fatal("no seeded employed Life found a job board")
	})
}
