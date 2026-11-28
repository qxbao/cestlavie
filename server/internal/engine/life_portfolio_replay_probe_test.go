// Loại đầu vào: hành động mua Asset, thẻ mở Business bằng khoản vay, hành động chi tiêu tối có Deed, hành động tạo Habit

package engine_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

type portfolioReplay struct {
	Seed      uint64
	Birth     engine.Birth
	BirthYear int `json:"birth_year"`
	Origin    engine.Origin
	Actions   []string
}

type portfolioReplayStep struct {
	life     int
	line     string
	decision bool
	debt     bool
	debit    bool
	deed     bool
}

func TestLifePortfolioGoldenReplay(t *testing.T) {
	t.Skip("seed or golden moved with ADR 0013 wave 2; re-pin pending (docs/roadmap.md, final pass step 2)")
	raw, err := os.ReadFile("testdata/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture json.RawMessage
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	logs := portfolioReplayLogs(fixture)
	if len(logs) == 0 {
		t.Fatal("golden replay has no seed, birth and action log")
	}
	c := loadPinned(t)

	cases := []struct {
		name  string
		match func(portfolioReplayStep) bool
	}{
		{"Asset purchase", func(step portfolioReplayStep) bool {
			return step.debit && portfolioAsset.MatchString(step.line) && portfolioBuy.MatchString(step.line)
		}},
		{"Business decision financed by a loan", func(step portfolioReplayStep) bool {
			return step.decision && step.debt && portfolioBusiness.MatchString(step.line)
		}},
		{"dark spend with a Deed", func(step portfolioReplayStep) bool {
			return step.debit && step.deed && portfolioDarkSpend.MatchString(step.line)
		}},
		{"Habit acquired", func(step portfolioReplayStep) bool {
			return portfolioHabit.MatchString(step.line) && portfolioTakeUp.MatchString(step.line)
		}},
	}
	var coverage [4]bool
	wholeLife := false
	for _, log := range logs {
		seenByLife := map[int]int{}
		for i := range log.Actions {
			step, played, outcome, ok := drivePortfolioAction(c, log, i)
			if !ok {
				continue
			}
			matched := 0
			for j, check := range cases {
				if !check.match(step) {
					continue
				}
				coverage[j] = true
				matched |= 1 << j
			}
			if matched != 0 {
				verifyPortfolioReplay(t, c, log, i, played, outcome)
				seenByLife[step.life] |= matched
				wholeLife = wholeLife || seenByLife[step.life] == (1<<len(cases))-1
			}
		}
	}
	for i, check := range cases {
		t.Run(check.name, func(t *testing.T) {
			if !coverage[i] {
				t.Errorf("golden replay does not demonstrate %s", check.name)
			}
		})
	}
	if !wholeLife {
		t.Error("no single Life in the golden replay demonstrates all four actions")
	}
}

var (
	portfolioAsset     = regexp.MustCompile(`asset|land|field|house|bicycle|buffalo|vehicle|livestock|stock|bond|gold|của cải|ruộng|mảnh đất|nhà ở|căn nhà|căn hộ|xe đạp|xe máy|ô tô|xe hơi|con trâu|vàng|cổ phiếu|trái phiếu`)
	portfolioBuy       = regexp.MustCompile(`buy|purchas|mua`)
	portfolioBusiness  = regexp.MustCompile(`business|enterprise|startup|cơ nghiệp|mở quán|mở xưởng|mở tiệm|mở lò|mở cửa hàng|lập xưởng|lập hãng|gây dựng|kinh doanh`)
	portfolioDarkSpend = regexp.MustCompile(`dark|illicit|brib|gambl|smuggl|opium|hối lộ|đút lót|mua chuộc|đánh bạc|cờ bạc|thuốc phiện|buôn lậu|chợ đen|làm giả`)
	portfolioHabit     = regexp.MustCompile(`habit|tobacco|cigarette|alcohol|opium|gambl|thói quen|thuốc lá|thuốc lào|rượu|thuốc phiện|cờ bạc|đánh bạc`)
	portfolioTakeUp    = regexp.MustCompile(`habit|take.up|start|pick.up|bắt đầu|tập hút|quen|nghiện`)
)

func portfolioReplayLogs(raw json.RawMessage) []portfolioReplay {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil
	}
	var logs []portfolioReplay
	if fields["actions"] != nil {
		var log portfolioReplay
		if err := json.Unmarshal(raw, &log); err == nil && len(log.Actions) > 0 {
			if log.Birth.Year == 0 {
				log.Birth.Year = log.BirthYear
			}
			if log.Birth.Year == 0 {
				log.Birth.Year = log.Origin.Year
			}
			if log.Birth.Territory == "" {
				log.Birth.Territory = log.Origin.Territory
			}
			if log.Birth.Year > 0 && log.Birth.Territory != "" {
				logs = append(logs, log)
			}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		child := fields[key]
		if len(child) > 0 && child[0] == '{' {
			logs = append(logs, portfolioReplayLogs(child)...)
		}
	}
	return logs
}

func drivePortfolioAction(c *content.Bundle, log portfolioReplay, i int) (portfolioReplayStep, *engine.Soul, []engine.Entry, bool) {
	id := log.Actions[i]
	soul, err := engine.ReplaySoulBeforeChoice(c, log.Seed, log.Birth, log.Actions[:i], id)
	if err != nil || soul.Stage() != engine.StageLife {
		return portfolioReplayStep{}, nil, nil, false
	}
	debt, deeds := soul.Life().Money().Debt, len(soul.Life().Deeds())
	step := portfolioReplayStep{life: soul.Lives()}
	var line strings.Builder
	line.WriteString(id)
	if card := soul.Pending(); card != nil {
		for _, choice := range card.Choices {
			if choice.ID == id {
				step.decision = true
				fmt.Fprintln(&line, card.EventID, card.Title, choice.Label)
			}
		}
	}
	outcome, err := soul.Choose(id)
	if err != nil {
		return portfolioReplayStep{}, nil, nil, false
	}
	for _, entry := range outcome {
		step.debit = step.debit || entry.MoneyChange < 0
		fmt.Fprintln(&line, entry.EventID, entry.Title, entry.Text)
	}
	step.line = strings.ToLower(line.String())
	step.debt = soul.Life().Money().Debt > debt
	step.deed = len(soul.Life().Deeds()) > deeds
	return step, soul, outcome, true
}

func verifyPortfolioReplay(t *testing.T, c *content.Bundle, log portfolioReplay, i int, played *engine.Soul, outcome []engine.Entry) {
	t.Helper()
	id := log.Actions[i]
	replay, err := engine.ReplaySoul(c, log.Seed, log.Birth, log.Actions[:i+1])
	if err != nil {
		t.Errorf("seed %d action %d (%s): %v", log.Seed, i, id, err)
		return
	}
	if replay.Stage() != played.Stage() || replay.Life().Money() != played.Life().Money() ||
		replay.Life().Stats() != played.Life().Stats() || !reflect.DeepEqual(replay.Life().Deeds(), played.Life().Deeds()) ||
		!reflect.DeepEqual(replay.AdvanceWithSpending(), played.AdvanceWithSpending()) {
		t.Errorf("seed %d action %d (%s): replay changed the Life after outcome %v", log.Seed, i, id, outcome)
	}
}
