// Loại đầu vào: trẻ chưa đến tuổi lao động, tuổi lao động có lời mời, điều kiện tuổi, tám Skill, Birth Standing, giới tính, niên đại, Territory, người thất nghiệp sau mất việc, nghề nông nghiệp năm 1880, nghề dịch vụ năm 2020, thăng bậc có lý do, Focus công việc, Focus cân bằng, Focus gia đình và bạn bè, Focus sức khỏe, Focus hoàn thiện bản thân, Focus sở thích, nhật ký lựa chọn, hiệu năng đầu vào lớn

package engine_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

type listedJob struct {
	id, name, sector string
	ranks            []string
}

type jobOffer struct {
	job    listedJob
	choice string
}

func careerJobIndex(t *testing.T) []listedJob {
	t.Helper()
	records, _ := careerRecords(t)
	jobs := make([]listedJob, 0, len(records))
	for _, r := range records {
		job := listedJob{yamlValue(r.node, "id"), yamlValue(r.node, "name", "name_vi", "title"), careerSector(r), nil}
		for _, rank := range careerRanks(r) {
			job.ranks = append(job.ranks, yamlValue(rank, "id"))
		}
		jobs = append(jobs, job)
	}
	if len(jobs) == 0 {
		t.Fatal("need authored Occupations to identify the jobs actually offered to a Life")
	}
	return jobs
}

func findOfferedJob(jobs []listedJob, id, label string) (listedJob, bool) {
	for _, job := range jobs {
		if id == job.id || strings.HasSuffix(id, ":"+job.id) {
			return job, true
		}
	}
	var best listedJob
	for _, job := range jobs {
		if len(job.name) > len(best.name) && strings.Contains(label, job.name) {
			best = job
		}
	}
	return best, best.id != ""
}

func careerView(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func careerString(m map[string]any, names ...string) string {
	for _, name := range names {
		for key, value := range m {
			if strings.ReplaceAll(strings.ToLower(key), "_", "") == name {
				if s, ok := value.(string); ok && s != "" {
					return s
				}
			}
		}
	}
	return ""
}

// Match through the exported play surface. A board may be a Decision or a list
// of job summaries on the Life. The names match the authored catalogue.
func observeOffers(t *testing.T, life *engine.Life, jobs []listedJob) []jobOffer {
	t.Helper()
	var offers []jobOffer
	if pending := life.Pending(); pending != nil {
		for _, option := range pending.Choices {
			if job, ok := findOfferedJob(jobs, option.ID, option.Label); ok {
				offers = append(offers, jobOffer{job, option.ID})
			}
		}
		card := strings.ToLower(pending.EventID)
		if len(offers) >= 2 || strings.Contains(card, "job") || strings.Contains(card, "offer") || strings.Contains(card, "occupation") {
			return offers
		}
		offers = nil
	}
	for _, name := range []string{"JobOffers", "OccupationOffers", "Offers"} {
		m := reflect.ValueOf(life).MethodByName(name)
		if !m.IsValid() || m.Type().NumIn() != 0 || m.Type().NumOut() != 1 || m.Type().Out(0).Kind() != reflect.Slice {
			continue
		}
		result := m.Call(nil)[0]
		for i := 0; i < result.Len(); i++ {
			item := result.Index(i)
			var id, label string
			if item.Kind() == reflect.String {
				id = item.String()
			} else {
				view := careerView(t, item.Interface())
				id = careerString(view, "occupationid", "occupation", "jobid", "job", "id")
				label = careerString(view, "name", "label", "title")
			}
			if job, ok := findOfferedJob(jobs, id, label); ok {
				offers = append(offers, jobOffer{job, ""})
			}
		}
		return offers
	}
	return nil
}

func startCareerLife(t *testing.T, b *content.Bundle, seed uint64, birth engine.Birth) *engine.Life {
	t.Helper()
	life, err := engine.Start(b, seed, birth)
	if err != nil {
		t.Fatal(err)
	}
	return life
}

func takeCareerChoice(t *testing.T, life *engine.Life, choice string) []engine.Entry {
	t.Helper()
	entries, err := life.Choose(choice)
	if err != nil {
		t.Fatalf("choice %q at %d: %v", choice, life.Year(), err)
	}
	return entries
}

func checkBoard(t *testing.T, year int, offers []jobOffer) {
	t.Helper()
	if len(offers) < 2 || len(offers) > 4 {
		t.Errorf("in %d got %d concrete job offers, want 2–4", year, len(offers))
	}
	seen := make(map[string]bool, len(offers))
	for _, offer := range offers {
		id := offer.job.id
		if seen[id] {
			t.Errorf("job %s is offered twice in %d", id, year)
		}
		seen[id] = true
	}
}

func TestOccupationLifeProbe(t *testing.T) {
	b, err := content.Load(careerContent)
	if err != nil {
		t.Fatal(err)
	}
	jobs := careerJobIndex(t)
	t.Run("ChildBeforeWorkingAge", func(t *testing.T) {
		for seed := uint64(1); seed <= 16; seed++ {
			life, offers := firstCareerBoard(t, b, seed, engine.Birth{Year: 1998, Territory: "russia"}, jobs, 5)
			if len(offers) != 0 {
				t.Errorf("seed %d: child aged %d received job offers", seed, life.Age())
			}
		}
	})
	t.Run("OffersAtWorkingAge", func(t *testing.T) {
		for seed := uint64(1); seed <= 64; seed++ {
			life, offers := firstCareerBoard(t, b, seed, engine.Birth{Year: 1998, Territory: "russia"}, jobs, 30)
			if len(offers) != 0 {
				checkBoard(t, life.Year(), offers)
				return
			}
		}
		t.Error("no Life received job offers on reaching working age")
	})
	for _, era := range []struct {
		year   int
		sector string
	}{{1880, "agriculture"}, {2019, "services"}} { // not 2020: the pandemic year's defining card comes before any board
		t.Run(fmt.Sprintf("%d_%s", era.year, era.sector), func(t *testing.T) {
			boards, total, dominant := 0, 0, 0
			for seed := uint64(1); seed <= 1100 && boards < 50; seed++ {
				// Sample different working ages so the survey does not encode the first-offer age.
				birth := engine.Birth{Year: era.year - 12 - int(seed%13), Territory: "russia"}
				life := startCareerLife(t, b, seed, birth)
				for life.Status() != engine.Dead && life.Year() <= era.year {
					life.Advance()
					if life.Status() == engine.Dead || life.Year() > era.year {
						break
					}
					if offers := observeOffers(t, life, jobs); len(offers) != 0 {
						if life.Year() == era.year {
							checkBoard(t, era.year, offers)
							boards++
							for _, offer := range offers {
								total++
								if offer.job.sector == era.sector {
									dominant++
								}
							}
						}
						break
					}
					if d := life.Pending(); d != nil {
						takeCareerChoice(t, life, d.Choices[0].ID)
					}
				}
			}
			if boards < 20 || dominant*2 <= total {
				t.Errorf("Russia %d: %d boards, %d/%d offers in %s; want at least 20 boards and a majority", era.year, boards, dominant, total, era.sector)
			}
		})
	}
	t.Run("JobPromotionWithReasonLossAndNewOffers", func(t *testing.T) {
		probeCareerReplay(t, b, jobs)
	})
	t.Run("OfferEligibility", func(t *testing.T) {
		probeCareerEligibility(t, b, jobs)
	})
}

func firstCareerBoard(t *testing.T, b *content.Bundle, seed uint64, birth engine.Birth, jobs []listedJob, lastAge int) (*engine.Life, []jobOffer) {
	t.Helper()
	life := startCareerLife(t, b, seed, birth)
	for life.Status() != engine.Dead && life.Age() <= lastAge {
		life.Advance()
		if life.Status() == engine.Dead || life.Age() > lastAge {
			break
		}
		if board := observeOffers(t, life, jobs); len(board) > 0 {
			return life, board
		}
		if d := life.Pending(); d != nil {
			takeCareerChoice(t, life, d.Choices[0].ID)
		}
	}
	return life, nil
}

func probeCareerEligibility(t *testing.T, b *content.Bundle, jobs []listedJob) {
	t.Helper()
	birth := engine.Birth{Year: 1999, Territory: "russia"}
	var player *engine.Life
	var job listedJob
	var seed uint64
	for seed = 1; seed <= 48; seed++ {
		life, board := firstCareerBoard(t, b, seed, birth, jobs, 28)
		if len(board) >= 2 {
			player, job = life, board[0].job
			break
		}
	}
	if player == nil {
		t.Fatal("need a working-age Life with offers for an eligibility comparison")
	}
	records, _ := careerRecords(t)
	i := slices.IndexFunc(records, func(r careerRecord) bool { return yamlValue(r.node, "id") == job.id })
	if i < 0 {
		t.Fatalf("missing catalogue entry for offered Occupation %s", job.id)
	}
	record := records[i]
	origin := player.Origin()
	sex := "female"
	if origin.Sex == sex {
		sex = "male"
	}
	standing := "slave"
	if origin.Standing == standing {
		standing = "free"
	}
	tests := []struct{ name, when string }{
		{"Age", fmt.Sprintf("age > %d", player.Age()+1)},
		{"BirthStanding", fmt.Sprintf("standing == %q", standing)},
		{"Sex", fmt.Sprintf("sex == %q", sex)},
		{"Era", "year < 1900"},
		{"Territory", `territory == "vietnam_north"`},
	}
	for _, skill := range content.Skills {
		// The highest possible threshold is still attainable in a mature career. A
		// new entrant whose Skill is below that line cannot satisfy the condition.
		if player.Skills()[skill] < 99 {
			tests = append(tests, struct{ name, when string }{"Skill/" + skill, "skills." + skill + " >= 100"})
		}
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture, err := content.Load(withCareerField(t, record, record.node, "when", test.when))
			if err != nil {
				t.Fatalf("valid Occupation constraint %q must load: %v", test.when, err)
			}
			life, board := firstCareerBoard(t, fixture, seed, birth, jobs, player.Age()+1)
			if len(board) == 0 {
				t.Fatal("the other eligible Occupations should still yield an offer board")
			}
			for _, offer := range board {
				if offer.job.id == job.id {
					t.Errorf("%s was offered in %d despite its exclusion by %s", job.id, life.Year(), test.when)
				}
			}
		})
	}
}

func currentCareerRank(t *testing.T, life *engine.Life, job listedJob) int {
	t.Helper()
	for _, name := range []string{"Occupation", "Job", "CurrentOccupation"} {
		m := reflect.ValueOf(life).MethodByName(name)
		if !m.IsValid() || m.Type().NumIn() != 0 || m.Type().NumOut() == 0 {
			continue
		}
		values := m.Call(nil)
		v := values[0]
		if v.Kind() == reflect.String && len(values) >= 2 {
			if v.String() != job.id {
				return 0
			}
			if values[1].Kind() == reflect.String {
				return slices.Index(job.ranks, values[1].String()) + 1
			}
			if values[1].CanInt() {
				return int(values[1].Int()) + 1
			}
		}
		if v.Kind() != reflect.Struct && v.Kind() != reflect.Pointer {
			continue
		}
		view := careerView(t, v.Interface())
		if careerString(view, "id", "occupationid", "occupation", "jobid", "job") != job.id {
			return 0
		}
		if rank := slices.Index(job.ranks, careerString(view, "rank", "rankid")); rank >= 0 {
			return rank + 1
		}
		for _, key := range []string{"rank_no", "rank_number", "rank"} {
			if number, ok := view[key].(float64); ok {
				return int(number) + 1
			}
		}
		return 1
	}
	return 0
}

func careerPromotionReason(entries []engine.Entry) bool {
	for _, e := range entries {
		description := strings.ToLower(e.EventID + " " + e.Title + " " + e.Text)
		if strings.TrimSpace(e.Explanation) != "" && (strings.Contains(description, "promot") ||
			strings.Contains(description, "thăng") || strings.Contains(description, "lên bậc")) {
			return true
		}
	}
	return false
}

func probeCareerReplay(t *testing.T, b *content.Bundle, jobs []listedJob) {
	t.Helper()
	var hired, promoted, lost int
	for seed := uint64(1); seed <= 240; seed++ {
		// Follow different occupations through the Depression and the postwar labor market.
		birth := engine.Birth{Year: 1900 + 40*int(seed%2), Territory: "usa"}
		life := startCareerLife(t, b, seed, birth)
		var log []string
		var held listedJob
		var rank int
		var explained, advanced, unemployed bool
		for life.Status() != engine.Dead && life.Age() < 55 {
			for _, year := range life.Advance() {
				explained = explained || careerPromotionReason(year.Entries)
			}
			if life.Status() == engine.Dead || life.Age() >= 55 {
				break
			}
			if held.id != "" {
				next := currentCareerRank(t, life, held)
				if !advanced && next > rank && explained {
					promoted++
					advanced = true
				}
				if !unemployed && advanced && next == 0 {
					lost++
					unemployed = true
				}
				rank = next
			}
			offers := observeOffers(t, life, jobs)
			if unemployed && len(offers) > 0 {
				checkBoard(t, life.Year(), offers)
				replayed, err := engine.Replay(b, seed, birth, log)
				if err != nil {
					t.Fatalf("seed %d cannot replay its career choices: %v", seed, err)
				}
				replayed.Advance()
				if got := observeOffers(t, replayed, jobs); replayed.Year() != life.Year() || !reflect.DeepEqual(got, offers) {
					t.Fatalf("seed %d: replay did not reproduce the new job offers in %d", seed, life.Year())
				}
				t.Logf("seed %d, birth %d: hired in %s, promoted with a reason, then received new offers in %d", seed, birth.Year, held.id, life.Year())
				return
			}
			pending := life.Pending()
			if pending == nil {
				continue
			}
			choice := pending.Choices[0].ID
			var selected listedJob
			if held.id == "" && len(offers) > 0 {
				offer := offers[int(seed)%len(offers)]
				if offer.choice != "" {
					choice, selected = offer.choice, offer.job
				}
			} else if held.id != "" && len(offers) > 0 {
				index := slices.IndexFunc(pending.Choices, func(option engine.ChoiceOption) bool {
					return !slices.ContainsFunc(offers, func(offer jobOffer) bool { return offer.choice == option.ID })
				})
				if index < 0 {
					break
				}
				choice = pending.Choices[index].ID
			}
			entries := takeCareerChoice(t, life, choice)
			log = append(log, choice)
			if selected.id != "" {
				if n := currentCareerRank(t, life, selected); n > 0 {
					held, rank, explained = selected, n, false
					hired++
				}
			} else if held.id != "" {
				explained = explained || careerPromotionReason(entries)
			}
		}
	}
	t.Errorf("no replayable Life completed hire → promotion with reason → loss → new offers (hires %d, promotions %d, losses %d)", hired, promoted, lost)
}

type focusMode struct {
	name string
	ids  []string
}

var focusModes = []focusMode{
	{"Work", []string{"work"}},
	{"Balance", []string{"balance", "balanced"}},
	{"FamilyAndFriends", []string{"family_and_friends", "family_friends", "family", "relationships", "family-friends"}},
	{"Health", []string{"health"}},
	{"SelfImprovement", []string{"self_improvement", "improvement", "study", "learn", "self-improvement"}},
	{"Hobbies", []string{"hobbies", "hobby"}},
}

// Use Replay's existing action-log seam. The year parameter has the same meaning
// as in the public PursuitAction format: the last year the player has seen.
func focusLogAction(year int, id string) string {
	return fmt.Sprintf("focus:%d:%s", year, id)
}

func TestFocusChoiceLogProbe(t *testing.T) {
	b, err := content.Load(careerContent)
	if err != nil {
		t.Fatal(err)
	}
	birth := engine.Birth{Year: 1992, Territory: "vietnam_south"}
	const seed = 1
	played := startCareerLife(t, b, seed, birth)
	var prefix []string
	for played.Status() != engine.Dead {
		played.Advance()
		d := played.Pending()
		if d == nil {
			break
		}
		if played.Age() >= 22 {
			break
		}
		choice := d.Choices[0].ID
		takeCareerChoice(t, played, choice)
		prefix = append(prefix, choice)
	}
	if played.Status() == engine.Dead || played.Pending() == nil {
		t.Fatal("fixture needs a Life at an adult decision")
	}
	year := played.Year()
	currentStats := played.Stats()
	choice := played.Pending().Choices[0].ID
	takeCareerChoice(t, played, choice)
	baseline := played.Advance()
	if len(baseline) == 0 || baseline[0].Year != year+1 {
		t.Fatalf("fixture needs to observe %d after the decision", year+1)
	}
	changed := 0
	validIDs := make(map[string]string)
	for _, mode := range focusModes {
		t.Run(mode.name, func(t *testing.T) {
			var focused *engine.Life
			var err error
			for _, id := range mode.ids {
				log := append(slices.Clone(prefix), focusLogAction(year, id))
				focused, err = engine.Replay(b, seed, birth, log)
				if err == nil {
					validIDs[mode.name] = id
					break
				}
			}
			if err != nil {
				t.Fatalf("choice log cannot replay Focus %s: %v", mode.name, err)
			}
			if focused.Year() != year || focused.Stats() != currentStats {
				t.Fatalf("Focus %s changed the year or its Stats before the next year", mode.name)
			}
			takeCareerChoice(t, focused, choice)
			years := focused.Advance()
			if len(years) == 0 || years[0].Year != year+1 {
				t.Fatalf("Focus change at %d must allow play in %d", year, year+1)
			}
			base, got := baseline[0], years[0]
			if got.Stats != base.Stats || !reflect.DeepEqual(got.Skills, base.Skills) || got.Money.YearlyIncome != base.Money.YearlyIncome {
				changed++
			}
		})
	}
	t.Run("EffectsInNextYear", func(t *testing.T) {
		if changed == 0 {
			t.Error("every Focus replay produced the same next-year effects as the original choice log")
		}
	})
	t.Run("PerfLargeChoiceLog", func(t *testing.T) {
		if validIDs["Work"] == "" || validIDs["Balance"] == "" {
			t.Skip("requires valid Work and Balance actions")
		}
		const size = 100_000
		// Compare replays of equally sized logs with changes made while the first year is displayed.
		// Both inputs use the normal choice-log entry point and change a player-controlled setting.
		displayYear := birth.Year
		base := make([]string, size)
		focus := make([]string, size)
		controlAction := engine.PursuitAction(displayYear, b.DefaultPursuit().ID, "")
		focusActions := [2]string{focusLogAction(displayYear, validIDs["Work"]), focusLogAction(displayYear, validIDs["Balance"])}
		for i := range base {
			base[i], focus[i] = controlAction, focusActions[i%2]
		}
		measure := func(log []string) time.Duration {
			start := time.Now()
			if _, err := engine.Replay(b, seed, birth, log); err != nil {
				t.Fatalf("replay of %d setting changes: %v", len(log), err)
			}
			return time.Since(start)
		}
		var controlTimes, focusTimes []time.Duration
		for range 3 {
			controlTimes = append(controlTimes, measure(base))
			focusTimes = append(focusTimes, measure(focus))
		}
		slices.Sort(controlTimes)
		slices.Sort(focusTimes)
		if focusTimes[1] > 3*controlTimes[1] {
			t.Errorf("100,000 Focus changes took %s vs %s for Pursuit changes, want ≤3×", focusTimes[1], controlTimes[1])
		}
	})
}
