// Loại đầu vào: Underworld spirit money and Hell Bank denominations, Christian obols, Purgatory masses, Purgatory indulgences, Norse gold rings, Islam without Money, small and large estates, no descendants, poor and rich living descendants, Role earnings, Pursuit earnings, guard bribe, Judge bribe, Naihe Bridge passage, Rebirth Gate upgrade, Meng Po payment, Realm guide, rank purchase, Judgment, mortal Money isolation, Rebirth

package engine_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"gopkg.in/yaml.v3"

	"cestlavie/server/balance"
	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

const estateCard = "afterlife_money_probe_estate"
const familyCard = "afterlife_money_probe_family"

func TestAfterlifeMoneyProbe(t *testing.T) {
	t.Parallel()
	c := loadAfterlifeMoneyProbe(t, true)
	balance.MuteImprints(c) // a rich Life earns an Imprint that pays the next one (ADR 0030): not the Afterlife Money measured here
	birth := engine.Birth{Territory: "vietnam_north", Year: 1910}
	// The lowest seed whose Life lives to the estate card at 42, married and single, with a Role and without.
	single := loadAfterlifeMoneyProbe(t, false)
	balance.MuteImprints(single)
	seed, ok := seedsearch.First(1, 200, func(seed uint64) bool {
		return reachesEstate(t, c, seed, birth, "marry") && reachesEstate(t, c, seed, birth, "alone") &&
			reachesEstate(t, single, seed, birth, "alone")
	})
	if !ok {
		t.Fatal("no fixture Life lives to the estate card")
	}
	start := func(t *testing.T, choice string) *driver {
		t.Helper()
		return afterlifeMoneyProbeDeath(t, c, seed, birth, choice)
	}
	open := func(t *testing.T, choice, cosmology string) *driver {
		t.Helper()
		d := start(t, choice)
		if v := d.s.Verdict(); v.Cosmology != cosmology {
			t.Fatalf("fixture reached %s/%s, want Cosmology %s", v.Cosmology, v.Realm, cosmology)
		}
		d.choose(engine.ChoiceContinue)
		return d
	}

	for _, tc := range []struct {
		name, choice, cosmology, currency string
	}{
		{"Underworld spirit money and Hell Bank denominations", "rich", "underworld", `minh[ _-]?tệ|âm[ _-]?phủ|spirit[ _-]?money|hell[ _-]?bank|joss`},
		{"Christian obols", "catholic", "christianity", `obol|ô[ _-]?bôn`},
		{"Norse gold rings", "norse", "norse", `gold[ _-]?ring|nhẫn[ _-]?vàng|vòng[ _-]?vàng`},
		{"Islam without Money", "muslim", "islam", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := open(t, tc.choice, tc.cosmology)
			balance, wallet, ok := observeAfterlifeMoney(d.s)
			if tc.currency == "" {
				if balance != 0 || regexp.MustCompile(`(?i)obol|gold[ _-]?ring|minh[ _-]?tệ|hell[ _-]?bank`).Match(wallet) {
					t.Fatalf("Islam acquired a wallet: %s", wallet)
				}
				return
			}
			if !ok || balance <= 0 {
				t.Fatalf("a substantial estate in %s must endow a positive Afterlife balance, got balance=%g wallet=%q", tc.cosmology, balance, wallet)
			}
			wallet = append(wallet, publicAfterlifeJSON(d.s.Afterlife().Cosmology())...)
			if !regexp.MustCompile(`(?i)` + tc.currency).Match(wallet) {
				t.Errorf("%s did not disclose its own currency: %s", tc.cosmology, wallet)
			}
			if tc.cosmology == "underworld" && !regexp.MustCompile(`(?i)[1-9]([., _]?[0-9]{3}){2}|million|billion|triệu|tỷ`).Match(wallet) {
				t.Errorf("no large Hell Bank denomination was visible: %s", wallet)
			}
		})
	}

	t.Run("small and large estates", func(t *testing.T) {
		poor, rich := open(t, "poor", "underworld"), open(t, "rich", "underworld")
		if poor.s.Life().Money().NetWorth >= rich.s.Life().Money().NetWorth {
			t.Fatal("fixture must present differently sized estates")
		}
		low, high := requireAfterlifeMoney(t, poor.s), requireAfterlifeMoney(t, rich.s)
		if high <= low {
			t.Errorf("a larger estate did not increase the funeral endowment: small=%g large=%g", low, high)
		}
	})

	t.Run("Judgment", func(t *testing.T) {
		poor, rich := start(t, "poor"), start(t, "rich")
		low, high := poor.s.Life(), rich.s.Life()
		if low.Money().NetWorth >= high.Money().NetWorth {
			t.Fatal("fixture must present differently sized estates")
		}
		if low.Age() != high.Age() || low.Faith() != high.Faith() || low.Stats().Devotion != high.Stats().Devotion ||
			!reflect.DeepEqual(low.Deeds(), high.Deeds()) {
			t.Fatal("fixture must hold age, Faith, devotion, and Deeds fixed")
		}
		if !reflect.DeepEqual(poor.s.Verdict(), rich.s.Verdict()) {
			t.Fatalf("changing only the fortune changed the verdict: small=%+v large=%+v", poor.s.Verdict(), rich.s.Verdict())
		}
	})

	t.Run("offerings", func(t *testing.T) {
		for _, tc := range []struct {
			name, low, high string
		}{
			{"no descendants", "childless", "rich"},
			{"poor and rich living descendants", "poor", "rich"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				low, high := open(t, tc.low, "underworld"), open(t, tc.high, "underworld")
				lowWealth, highWealth := livingDescendantWealth(low.s.Afterlife()), livingDescendantWealth(high.s.Afterlife())
				if len(highWealth) == 0 || (tc.low == "childless" && len(lowWealth) != 0) ||
					(tc.low == "poor" && (len(lowWealth) != len(highWealth) || lowWealth[0] >= highWealth[0])) {
					t.Fatalf("fixture descendants' Wealth: low=%v high=%v", lowWealth, highWealth)
				}
				// Withdraw the opening endowment from each observation. The two Souls spend
				// the same first year in the same Realm, with the same Pursuit and Role.
				lowGain := firstAfterlifeMoneyGain(t, low)
				highGain := firstAfterlifeMoneyGain(t, high)
				if highGain <= lowGain {
					t.Errorf("first-year income did not rise with the living descendants' Wealth: low=%g high=%g", lowGain, highGain)
				}
			})
		}
	})

	t.Run("Pursuit earnings", func(t *testing.T) {
		idle := open(t, "rich", "underworld")
		main, _ := idle.s.Afterlife().Pursuit()
		idleGain := firstAfterlifeMoneyGain(t, idle)
		for _, p := range idle.s.Afterlife().Realm().Pursuits {
			if p.ID == main {
				continue
			}
			work := open(t, "rich", "underworld")
			if err := work.s.SetPursuit(work.s.Afterlife().Year(), p.ID, ""); err != nil {
				continue
			}
			if firstAfterlifeMoneyGain(t, work) > idleGain {
				return
			}
		}
		t.Error("none of the Realm's available working Pursuits paid more than waiting")
	})

	t.Run("Role earnings", func(t *testing.T) {
		withRole := open(t, "childless", "underworld")
		withoutRole := afterlifeMoneyProbeDeath(t, single, seed, birth, "childless")
		withoutRole.choose(engine.ChoiceContinue)
		a, b := withRole.s.Afterlife(), withoutRole.s.Afterlife()
		if a.Role() == nil || b.Role() != nil || a.Heirs() != 0 || b.Heirs() != 0 || a.Realm().ID != b.Realm().ID {
			t.Fatal("fixture must vary only Role eligibility in the same Realm, with no descendants")
		}
		if gain, control := firstAfterlifeMoneyGain(t, withRole), firstAfterlifeMoneyGain(t, withoutRole); gain <= control {
			t.Errorf("holding a Role paid no additional income: role=%g control=%g", gain, control)
		}
	})

	for _, tc := range afterlifePayments {
		t.Run(tc.name, func(t *testing.T) {
			d := open(t, tc.choice, tc.cosmology)
			if tc.cosmology == "christianity" && d.s.Afterlife().Realm().ID != "purgatory" {
				t.Fatalf("fixture did not reach Purgatory: %s", d.s.Afterlife().Realm().ID)
			}
			payAfterlifeOption(t, d, tc)
		})
	}

	t.Run("mortal Money isolation", func(t *testing.T) {
		poor, rich := open(t, "poor", "underworld"), open(t, "rich", "underworld")
		poor.openGate()
		rich.openGate()
		if requireAfterlifeMoney(t, rich.s) <= requireAfterlifeMoney(t, poor.s) {
			t.Fatal("the fixture must bring different Afterlife balances to the Gate")
		}
		for _, option := range poor.s.Gate().Options {
			if option.ID == content.LineageGateID || !slices.ContainsFunc(rich.s.Gate().Options, func(other engine.GateOption) bool { return option.ID == other.ID }) {
				continue
			}
			for _, d := range []*driver{poor, rich} {
				d.choose(option.ID)
				d.until(engine.StageLife)
			}
			if poor.s.Life().Origin() != rich.s.Life().Origin() || poor.s.Life().Money() != rich.s.Life().Money() {
				t.Error("the same rebirth option produced different mortal birth economics after different Afterlife balances")
			}
			return
		}
		t.Fatal("the fixture needs a shared Gate option outside the lineage")
	})

	t.Run("Rebirth", func(t *testing.T) {
		d := open(t, "rich", "underworld")
		if wealth := livingDescendantWealth(d.s.Afterlife()); !slices.ContainsFunc(wealth, func(w int) bool { return w >= 80 }) {
			t.Fatalf("the replay fixture needs a rich, living descendant: Wealth=%v", wealth)
		}
		if firstAfterlifeMoneyGain(t, d) <= 0 {
			t.Fatal("the funded lineage generated no Afterlife income")
		}
		payAfterlifeOption(t, d, guardBribe)
		payAfterlifeOption(t, d, gateUpgrade)
		if after := requireAfterlifeMoney(t, d.s); after <= 0 {
			t.Fatalf("the fixture must hold leftover Money after the Guard and Gate payments, got %g", after)
		}
		if d.s.Stage() == engine.StageAfterlife {
			d.openGate()
		}
		if gate := d.s.Gate(); gate != nil {
			d.choose(gate.Options[0].ID)
		}
		checkpoint, err := engine.ReplaySoul(c, seed, birth, d.log)
		if err != nil {
			t.Fatal(err)
		}
		if actual, replay := requireAfterlifeMoney(t, d.s), requireAfterlifeMoney(t, checkpoint); actual != replay ||
			!reflect.DeepEqual(d.s.Pending(), checkpoint.Pending()) || !reflect.DeepEqual(briberyDeeds(d.s), briberyDeeds(checkpoint)) {
			t.Error("the log changed the wallet, pending scene, or bribery Deeds before rebirth")
		}
		d.until(engine.StageLife)
		if balance, _, _ := observeAfterlifeMoney(d.s); balance != 0 {
			t.Errorf("the new Life kept an Afterlife balance of %g", balance)
		}
		replayed, err := engine.ReplaySoul(c, seed, birth, d.log)
		if err != nil {
			t.Fatal(err)
		}
		if replayed.Stage() != engine.StageLife || replayed.Lives() != 2 ||
			!reflect.DeepEqual(replayed.Chronicle(), d.s.Chronicle()) || replayed.Life().Money() != d.s.Life().Money() {
			t.Error("replaying the action log changed the rebirth or its mortal Money")
		}
	})
}

type afterlifePayment struct {
	name, choice, cosmology string
	act, subject            string
	gate, potion, bribery   bool
}

var guardBribe = afterlifePayment{name: "guard bribe", choice: "rich", cosmology: "underworld", act: `brib|hối lộ|đút lót|lót tay`, subject: `guard|lính canh|quỷ canh|lính gác`, bribery: true}
var gateUpgrade = afterlifePayment{name: "Rebirth Gate upgrade", choice: "rich", cosmology: "underworld", act: `pay|buy|upgrade|premium|trả|mua|phí|minh tệ`, subject: `gate|rebirth|luân hồi|đầu thai|tái sinh|kiếp`, gate: true}

var afterlifePayments = []afterlifePayment{
	guardBribe,
	{name: "Judge bribe", choice: "rich", cosmology: "underworld", act: `brib|hối lộ|đút lót|lót tay`, subject: `judge|phán quan|diêm vương`, bribery: true},
	{name: "Naihe Bridge passage", choice: "rich", cosmology: "underworld", act: `pay|buy|toll|fee|trả|mua|nộp|phí`, subject: `naihe|nại hà|cầu`, gate: true},
	gateUpgrade,
	{name: "Meng Po payment", choice: "rich", cosmology: "underworld", act: `pay|buy|brib|trả|mua|hối lộ|đút lót`, subject: `meng[ _-]?po|mạnh bà`, gate: true, potion: true},
	{name: "Realm guide", choice: "rich", cosmology: "underworld", act: `pay|hire|buy|trả|thuê|mua`, subject: `guide|dẫn đường|dẫn lối`, gate: false},
	{name: "rank purchase", choice: "rich", cosmology: "underworld", act: `pay|buy|trả|mua`, subject: `rank|promotion|chức|cấp bậc`, gate: false},
	{name: "Purgatory masses", choice: "catholic", cosmology: "christianity", act: `mass|thánh lễ|lễ cầu hồn`},
	{name: "Purgatory indulgences", choice: "catholic", cosmology: "christianity", act: `indulgence|ân xá`},
}

func payAfterlifeOption(t *testing.T, d *driver, payment afterlifePayment) {
	t.Helper()
	act := regexp.MustCompile(`(?i)` + payment.act)
	subject := regexp.MustCompile(`(?i)` + payment.subject)
	for i := range 28 {
		s := d.s
		if id := matchingAfterlifePayment(s, act, subject); id != "" {
			before := requireAfterlifeMoney(t, s)
			life := s.Life()
			mortal := life.Money()
			deedsBefore := len(briberyDeeds(s))
			d.choose(id)
			if after := requireAfterlifeMoney(t, s); after < 0 || after >= before {
				t.Fatalf("%s did not debit the wallet: before=%g after=%g", payment.name, before, after)
			}
			if life.Money() != mortal {
				t.Errorf("%s changed mortal Money", payment.name)
			}
			if payment.bribery && len(briberyDeeds(s)) <= deedsBefore {
				t.Errorf("%s produced no bribery Deed", payment.name)
			}
			return
		}
		if p := s.Pending(); p != nil {
			if s.Stage() == engine.StageGate && payment.potion {
				d.choose(s.Gate().Options[0].ID)
				continue
			}
			if s.Stage() != engine.StageAfterlife {
				break
			}
			d.choose(d.pick(p))
			continue
		}
		if s.Stage() != engine.StageAfterlife {
			break
		}
		d.reborn = payment.gate && i >= 2 // accept the rebirth Offer when it comes
		s.Advance()
		d.log = append(d.log, engine.AdvanceAction)
	}
	t.Fatalf("no playable %s option appeared in the wallet or its Realm's scenes", payment.name)
}

func matchingAfterlifePayment(s *engine.Soul, act, subject *regexp.Regexp) string {
	if p := s.Pending(); p != nil {
		for _, option := range p.Choices {
			action := option.ID + " " + option.Label
			if act.MatchString(action) && subject.MatchString(action+" "+p.Title+" "+p.EventID) {
				return option.ID
			}
		}
	}
	if gate := s.Gate(); gate != nil {
		for _, option := range gate.Options {
			action := option.ID + " " + option.Label + " " + option.CostText
			if act.MatchString(action) && subject.MatchString(action+" gate") {
				return option.ID
			}
		}
	}
	_, wallet, _ := observeAfterlifeMoney(s)
	views := []any{decodeAfterlifeJSON(wallet)}
	for _, receiver := range []any{s, s.Afterlife()} {
		for _, name := range []string{"AfterlifeMoneyOptions", "MoneyOptions", "SpendOptions", "Purchases"} {
			views = append(views, decodeAfterlifeJSON(probePublicMethod(receiver, name)))
		}
	}
	for _, view := range views {
		if id := findWalletPayment(view, act, subject); id != "" {
			return id
		}
	}
	return ""
}

func findWalletPayment(value any, act, subject *regexp.Regexp) string {
	switch value := value.(type) {
	case []any:
		for _, item := range value {
			if id := findWalletPayment(item, act, subject); id != "" {
				return id
			}
		}
	case map[string]any:
		var id string
		for _, key := range []string{"choice_id", "ChoiceID", "action_id", "ActionID", "id", "ID"} {
			if id, _ = value[key].(string); id != "" {
				break
			}
		}
		var label string
		for _, key := range []string{"label", "Label", "name", "Name", "title", "Title", "kind", "Kind", "cost_text", "CostText"} {
			text, _ := value[key].(string)
			label += " " + text
		}
		if id != "" && act.MatchString(id+label) && subject.MatchString(id+label) {
			return id
		}
		for _, key := range []string{"options", "Options", "actions", "Actions", "purchases", "Purchases"} {
			if id := findWalletPayment(value[key], act, subject); id != "" {
				return id
			}
		}
	}
	return ""
}

func briberyDeeds(s *engine.Soul) []engine.Deed {
	deeds := s.Life().Deeds()
	for _, receiver := range []any{s, s.Afterlife()} {
		var ledger []engine.Deed
		if raw := probePublicMethod(receiver, "Deeds"); json.Unmarshal(raw, &ledger) == nil {
			deeds = append(deeds, ledger...)
		}
	}
	return slices.DeleteFunc(deeds, func(d engine.Deed) bool { return d.Kind != "bribery" })
}

func loadAfterlifeMoneyProbe(t *testing.T, allowRole bool) *content.Bundle {
	t.Helper()
	var card strings.Builder
	card.WriteString(`
- id: afterlife_money_probe_family
  status: draft
  title: Chuyện lập gia đình
  text: Người bạn thương ngỏ ý muốn cùng bạn dựng một mái nhà.
  when: age >= 22
  weight: 1000000
  once: true
  choices:
    - id: marry
      label: Đồng ý kết hôn
      outcomes:
        - weight: 1
          text: Hai người làm một lễ cưới nhỏ, rồi có một đứa con.
          figures: [{role: spouse, attachment: 90, loyalty: 90}, {role: child, attachment: 80}]
    - id: alone
      label: Chọn sống một mình
      outcomes:
        - weight: 1
          text: Bạn nói thẳng rằng mình chưa muốn lập gia đình.
- id: afterlife_money_probe_estate
  status: draft
  title: Những ngày cuối đời
  text: Sức bạn đã cạn. Bạn nhờ người thân thu xếp giấy tờ trước khi quá muộn.
  when: age >= 42
  weight: 1000000
  once: true
  choices:
`)
	for _, tc := range []struct {
		id, label, faith, branch string
		money                    int
	}{
		{"poor", "Để lại căn nhà đang thế chấp", "folk", "", -20},
		{"rich", "Gửi giấy tờ thừa kế cho người thân", "folk", "", 80},
		{"catholic", "Nhờ người thân mời linh mục", "christian", "catholic", 80},
		{"norse", "Gọi những người cùng thờ thần Bắc Âu", "other", "asatru", 80},
		{"muslim", "Nhờ cộng đồng Hồi giáo lo tang lễ", "muslim", "", 80},
	} {
		fmt.Fprintf(&card, `    - id: %s
      label: %s
      outcomes:
        - weight: 1
          text: Bạn dặn dò xong rồi nằm nghỉ.
          faith: %s
          effects: {health: -100, devotion: -35, money: %d}
`, tc.id, tc.label, tc.faith, tc.money)
		if tc.branch != "" {
			fmt.Fprintf(&card, "          branch: %s\n", tc.branch)
		}
	}
	// A fixture (ADR 0014): the two cards above are the whole catalogue of draws, on the shipped rules.
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	if !allowRole {
		const rolePath = "afterlife/roles.yml"
		var doc yaml.Node
		if err := yaml.Unmarshal(files[rolePath].Data, &doc); err != nil {
			t.Fatal(err)
		}
		for _, role := range moneyProbeYAMLValue(t, doc.Content[0], "roles").Content {
			if moneyProbeYAMLValue(t, role, "id").Value == "underworld_service" {
				moneyProbeYAMLValue(t, role, "entry").Value = "false"
			}
		}
		data, err := yaml.Marshal(&doc)
		if err != nil {
			t.Fatal(err)
		}
		files[rolePath] = &fstest.MapFile{Data: data}
	}
	return fixtureBundle(t, files, fstest.MapFS{"events/afterlife_money_probe.yml": {Data: []byte(card.String())}})
}

// reachesEstate reports whether the Life of seed lives to the estate card, answering the family card with family.
func reachesEstate(t *testing.T, c *content.Bundle, seed uint64, birth engine.Birth, family string) bool {
	s, err := engine.StartSoul(c, seed, birth)
	if err != nil {
		t.Error(err)
		return false
	}
	for range 150 {
		s.AdvanceToDecision()
		p := s.Pending()
		if s.Stage() != engine.StageLife || p == nil {
			return false
		}
		if p.EventID == estateCard {
			return true
		}
		choice := p.Choices[0].ID
		if p.EventID == familyCard {
			choice = family
		}
		if _, err := s.Choose(choice); err != nil {
			t.Error(err)
			return false
		}
	}
	return false
}

func afterlifeMoneyProbeDeath(t *testing.T, c *content.Bundle, seed uint64, birth engine.Birth, choice string) *driver {
	t.Helper()
	d := newDriver(t, c, seed, birth)
	familyChoice := "marry"
	if choice == "childless" {
		familyChoice, choice = "alone", "rich"
	}
	for range 150 {
		d.s.AdvanceToDecision()
		if d.s.Stage() != engine.StageLife || d.s.Pending() == nil {
			break
		}
		p := d.s.Pending()
		switch p.EventID {
		case estateCard:
			d.choose(choice)
			d.until(engine.StageJudgment)
			return d
		case familyCard:
			d.choose(familyChoice)
		default:
			d.choose(d.pick(p))
		}
	}
	t.Fatal("the seeded Life did not reach the estate decision")
	return nil
}

func livingDescendantWealth(a *engine.Afterlife) []int {
	var wealth []int
	for _, figure := range a.Living() {
		if figure.Alive && figure.Generation > 0 {
			wealth = append(wealth, figure.Wealth)
		}
	}
	return wealth
}

func firstAfterlifeMoneyGain(t *testing.T, d *driver) float64 {
	t.Helper()
	a := d.s.Afterlife()
	before := requireAfterlifeMoney(t, d.s)
	main, second := a.Pursuit()
	d.pursuit(a.Year()+1, main, second)
	if d.s.Stage() != engine.StageAfterlife || a.Year() != 1 {
		t.Fatalf("fixture did not run exactly its first Afterlife year: stage=%s year=%d", d.s.Stage(), a.Year())
	}
	return requireAfterlifeMoney(t, d.s) - before
}

func requireAfterlifeMoney(t *testing.T, s *engine.Soul) float64 {
	t.Helper()
	balance, wallet, ok := observeAfterlifeMoney(s)
	if !ok {
		t.Fatalf("%s has no observable Afterlife Money balance: %q", s.Stage(), wallet)
	}
	return balance
}

// Discover the public wallet projection so the probe also compiles before the economy exists.
// A Soul-level amount must be specifically labeled Afterlife Money because Life has its own Money.
func observeAfterlifeMoney(s *engine.Soul) (float64, []byte, bool) {
	receivers := []struct {
		value any
		names []string
	}{{s, []string{"AfterlifeMoney", "AfterlifeWallet"}}}
	if a := s.Afterlife(); a != nil {
		receivers = append(receivers, struct {
			value any
			names []string
		}{a, []string{"AfterlifeMoney", "Money", "Wallet", "Economy", "Balance", "MoneyBalance"}})
	}
	for _, receiver := range receivers {
		for _, name := range receiver.names {
			raw := probePublicMethod(receiver.value, name)
			if n, ok := afterlifeMoneyAmount(decodeAfterlifeJSON(raw)); ok {
				return n, raw, true
			}
		}
	}
	if a := s.Afterlife(); a != nil {
		raw := publicAfterlifeJSON(a.Stats())
		if n, ok := afterlifeMoneyAmount(decodeAfterlifeJSON(raw)); ok {
			return n, raw, true
		}
	}
	return 0, nil, false
}

func publicAfterlifeJSON(value any) []byte {
	raw, _ := json.Marshal(value)
	return raw
}

func probePublicMethod(receiver any, name string) []byte {
	v := reflect.ValueOf(receiver)
	if !v.IsValid() || v.IsNil() {
		return nil
	}
	method := v.MethodByName(name)
	if !method.IsValid() || method.Type().NumIn() != 0 || method.Type().NumOut() != 1 {
		return nil
	}
	return publicAfterlifeJSON(method.Call(nil)[0].Interface())
}

func decodeAfterlifeJSON(raw []byte) any {
	var object any
	_ = json.Unmarshal(raw, &object)
	return object
}

func afterlifeMoneyAmount(value any) (float64, bool) {
	switch value := value.(type) {
	case float64:
		return value, true
	case map[string]any:
		for _, key := range []string{"balance", "amount", "afterlife_money", "afterlifemoney", "money", "wallet", "units", "total"} {
			for name, amount := range value {
				if strings.EqualFold(name, key) {
					return afterlifeMoneyAmount(amount)
				}
			}
		}
	}
	return 0, false
}
