package engine

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"cestlavie/server/content"
)

// Cơ nghiệp (ADR 0012, fourth arc): a business is found through the plan row "Tìm hiểu việc khởi nghiệp", which
// schedules the business_offer card; the card lists the types that fit the Life, then asks how to pay and whether to
// hire. A running business is changed through the actions of the Cơ nghiệp card (expand, hire, borrow, sell, hand
// over, close). Every number is content (BusinessRules and the type's own fields).

const (
	bizTypePrefix  = "biz_type_"
	bizStreamYear  = 0xe5baa29d // the yearly roll of every business
	bizEnoughAdult = adultAge
)

// bizOffer marks the business_offer card as on screen: its type choice hands over to the investment cards.
type bizOffer struct{}

// BusinessAction is something the player can do with a running business: its choice id, what it costs or brings
// and whether it can be done now.
type BusinessAction struct {
	Verb, ChoiceID, Title string
	Amount                float64 // real money: the cost, or the proceeds when Gain
	Gain                  bool
	Enabled               bool
}

// DecisionFigure is one amount shown on an engine card to compare against (the current job's pay, an estimate).
type DecisionFigure struct {
	Label  string  `json:"label"`
	Amount float64 `json:"amount"` // real money
}

func (l *Life) bizRules() *content.BusinessRules { return &l.c.Investment.BusinessRules }

func (l *Life) businessDef(id string) *content.Business {
	for i := range l.c.Investment.Businesses {
		if l.c.Investment.Businesses[i].ID == id {
			return &l.c.Investment.Businesses[i]
		}
	}
	return nil
}

// tradeYears is the years the Life has spent in the Occupations of a business type, capped at the full benefit.
func (l *Life) tradeShare(def *content.Business) (years int, share float64) {
	for _, id := range def.Trade {
		years += l.investment.tradeYears[id]
	}
	return years, math.Min(1, float64(years)/float64(l.bizRules().ExperienceYears))
}

func (l *Life) holdsCredential(def *content.Business) bool {
	env := l.workEnv(l.year)
	for _, id := range def.Credentials {
		if env.Credentials[id] {
			return true
		}
	}
	return false
}

// bizFits reports whether the business card may offer the type now.
func (l *Life) bizFits(def *content.Business) bool {
	if !def.Available(l.envAt(l.money.Year)) || l.businessIndex(def.ID) >= 0 || !def.Dark && l.c.Investment.PrivateBanned(l.terr.ID, l.money.Year) {
		return false
	}
	if years, _ := l.tradeShare(def); years < def.NeedYears {
		return false
	}
	if def.NeedCredential && !l.holdsCredential(def) {
		return false
	}
	price := def.Price * l.market.medianIncome
	return l.money.Savings >= price || l.businessLender() != nil
}

// baseQuality is the expected quality of a year (0 to 1) before the year's luck: the Life's Skill, education,
// experience in the trade and the economy of the time.
func (l *Life) baseQuality(def *content.Business) float64 {
	_, exp := l.tradeShare(def)
	skill := math.Min(1, float64(l.skills["commerce"])/60)
	know := float64(l.stats.Knowledge) / 100
	q := 0.4 + 0.3*skill + 0.2*(know-0.3) + 0.2*exp - 0.5*l.economy.unrest
	if l.recession() {
		q -= 0.15
	}
	return math.Max(0, math.Min(1, q))
}

// recession reports a fall of the Territory's GDP per person from last year, or heavy unrest.
func (l *Life) recession() bool {
	prev := economyAt(l.terr, l.year-1, l.worldLine).gdp
	return prev > 0 && l.economy.gdp < prev*(1-l.bizRules().RecessionDrop) || l.economy.unrest >= 0.2
}

// orOne is v, or 1 when the multiplier is not set.
func orOne(v float64) float64 {
	if v == 0 {
		return 1
	}
	return v
}

// closureRisk is the chance that the business closes this year.
func (l *Life) closureRisk(b *ownedBusiness) float64 {
	r := l.bizRules()
	_, exp := l.tradeShare(&b.def)
	skill := math.Min(1, float64(l.skills["commerce"])/60)
	know := float64(l.stats.Knowledge) / 100
	risk := b.def.Closure * (1 - r.ExperienceCut*exp) * (1 - r.SkillCut*skill) *
		(1 - r.EducationCut*math.Max(-0.5, math.Min(1, (know-0.3)/0.5)))
	if l.holdsCredential(&b.def) {
		risk *= 0.85
	}
	if b.Years <= 1 {
		risk *= r.FirstYearClosure
	}
	switch b.Tone { // last year's result, before this year's line resets it
	case content.ToneGood:
		risk *= orOne(r.GoodYearClosure)
	case content.ToneHard:
		risk *= orOne(r.HardYearClosure)
	}
	leading := b.Size >= r.LeadingSize
	if leading {
		risk *= r.LeadingClosure
	} else if l.recession() {
		risk *= r.RecessionClosure
	}
	return math.Max(0.005, math.Min(0.6, risk))
}

// ownerShare is how much of the owner's time the business gets: all of it, or part of it beside a job.
func (l *Life) ownerShare() float64 {
	if l.work.job != nil && !l.work.retired {
		return l.bizRules().PartTime
	}
	return 1
}

func (l *Life) capacity(b *ownedBusiness) float64 {
	return l.ownerShare() + l.bizRules().StaffCapacity*float64(b.Staff)
}

func bizProfit(def *content.Business, quality float64) float64 {
	if len(def.Profit) < 2 {
		return 0
	}
	return def.Profit[0] + (def.Profit[1]-def.Profit[0])*quality
}

func (l *Life) stageName(size int) string {
	st := l.bizRules().Stages
	if len(st) == 0 {
		return ""
	}
	return st[max(0, min(len(st)-1, size-1))]
}

func (l *Life) bizLine(lines []string, title string, salt int) string {
	if len(lines) == 0 {
		return title
	}
	return strings.ReplaceAll(lines[int(mix(l.seed, l.year, uint64(salt))%uint64(len(lines)))], "{title}", strings.ToLower(title))
}

// openedBusiness builds the holding of a business the Life has just opened.
func (l *Life) openedBusiness(def *content.Business, staff int) ownedBusiness {
	stake := def.Price * l.market.medianIncome
	return ownedBusiness{def: *def, stake: stake,
		BusinessHolding: BusinessHolding{ID: def.ID, Title: def.Title, Dark: def.Dark, Size: 1, Staff: staff, Value: stake,
			Stage: l.stageName(1)}}
}

func (l *Life) addBusiness(b ownedBusiness) {
	l.investment.businesses = append(l.investment.businesses, b)
	if l.investment.ownedBusinesses == nil {
		l.investment.ownedBusinesses = make(map[string]bool)
	}
	l.investment.ownedBusinesses[b.ID] = true
	l.investment.value += b.Value
	l.changeMoney(0)
}

// businessOfferCard builds the business_offer card, or a bare "nothing fits" card when no type does.
func (l *Life) businessOfferCard(ev *content.Event) *Decision {
	r := l.bizRules()
	var fit, open, dark []*content.Business
	for i := range l.c.Investment.Businesses {
		def := &l.c.Investment.Businesses[i]
		if !l.bizFits(def) {
			continue
		}
		switch years, _ := l.tradeShare(def); {
		case def.Dark:
			if l.stats.Heat >= r.DarkOfferHeat || l.stats.Underworld >= r.DarkOfferHeat {
				dark = append(dark, def)
			}
		case years > 0:
			fit = append(fit, def)
		default:
			open = append(open, def)
		}
	}
	rng := l.workRand(l.year, 0x7b1d0ff3)
	shuffle := func(s []*content.Business) {
		rng.Shuffle(len(s), func(i, j int) { s[i], s[j] = s[j], s[i] })
	}
	shuffle(open)
	shuffle(dark)
	// The trade the Life knows leads, then one dark type if its ties call for it, then whatever else fits.
	list := slices.Clone(fit)
	if len(dark) > 0 {
		list = append(list, dark[0])
	}
	list = append(list, open...)
	if len(list) > r.OfferSize {
		list = list[:r.OfferSize]
	}
	l.pendingOffer = &bizOffer{}
	picture := l.picture(ev.Scene)
	d := &Decision{EventID: ev.ID, Title: ev.Title, Text: ev.Text, Picture: picture}
	for _, def := range list {
		years, _ := l.tradeShare(def)
		detail := def.Text
		if years > 0 {
			detail += fmt.Sprintf(" Bạn đã có %d năm làm nghề này.", years)
		}
		d.Choices = append(d.Choices, ChoiceOption{ID: bizTypePrefix + def.ID, Label: def.Title, Risk: bizRisk(def), Detail: detail,
			Price: def.Price * l.market.medianIncome, Effects: nil})
	}
	decline := ev.Choices[0]
	d.Choices = append(d.Choices, ChoiceOption{ID: decline.ID, Label: decline.Label, Risk: RiskLow})
	if len(list) == 0 {
		d.Text = "Bạn hỏi quanh một vòng nhưng chưa thấy mối làm ăn nào hợp với mình, nhất là khi vốn còn mỏng."
		if l.c.Investment.PrivateBanned(l.terr.ID, l.money.Year) {
			d.Text = "Bạn hỏi quanh một vòng, nhưng lúc này buôn bán tư nhân bị cấm: không ai dám đứng ra mở cơ sở."
		}
	}
	return d
}

// bizRisk is the qualitative risk of a business type: its closure risk, or the authored one of a dark type.
func bizRisk(def *content.Business) string {
	if def.Risk != "" {
		return def.Risk
	}
	switch {
	case def.Closure < 0.08:
		return RiskLow
	case def.Closure < 0.12:
		return RiskMedium
	default:
		return RiskHigh
	}
}

// chooseBusinessOffer answers the business_offer card. Choosing a type answers the card and hands over to the
// investment cards (how to pay, whether to hire), which the client already shows in the Spend dialog or the page.
func (l *Life) chooseBusinessOffer(choiceID string) ([]Entry, error) {
	card := l.cur.Decision
	if !slices.ContainsFunc(card.Choices, func(c ChoiceOption) bool { return c.ID == choiceID }) {
		return nil, fmt.Errorf("choice %q does not belong to card %q", choiceID, card.EventID)
	}
	ev := l.c.Event(content.BusinessOfferID)
	if choiceID == content.BusinessDeclineID {
		entry := l.resolve(ev.ID, "", ev.Choices[0].Outcomes, true)
		l.pendingOffer = nil
		l.finishChoice()
		return []Entry{entry}, nil
	}
	id, _ := strings.CutPrefix(choiceID, bizTypePrefix)
	def := l.businessDef(id)
	if def == nil || !l.bizFits(def) {
		return nil, fmt.Errorf("business type %q is unavailable", id)
	}
	l.pendingOffer = nil
	l.finishChoice()
	l.investment.offerLoan = false
	l.askBizPay(def)
	return nil, nil
}

func (l *Life) askBizPay(def *content.Business) {
	price := def.Price * l.market.medianIncome
	var choices []ChoiceOption
	if l.money.Savings >= price {
		choices = append(choices, ChoiceOption{ID: "capital", Label: "Dùng tiền dành dụm", Risk: bizRisk(def)})
	}
	if lender := l.businessLender(); lender != nil {
		choices = append(choices, ChoiceOption{ID: "loan", Label: interestLabel("Vay tiền từ "+lender.Name, lender.Rate),
			Risk: riskier(bizRisk(def), loanRisk(lender.Rate))})
	}
	l.askInvestment(def.ID, content.BusinessOfferID, def.Title, def.Text, "bizpay", def.Scene, choices...)
	l.investment.decision.Figures = []DecisionFigure{{Label: "Vốn mở cơ nghiệp", Amount: price}, {Label: "Tiền dành dụm hiện có", Amount: max(0, l.money.Savings)}}
}

// askBizStaff asks whether to hire, with the pay of the current job and the estimated profits to compare.
func (l *Life) askBizStaff(def *content.Business) {
	r := l.bizRules()
	median := l.market.medianIncome
	q := l.baseQuality(def)
	alone := bizProfit(def, q) * l.ownerShare()
	withStaff := bizProfit(def, q)*(l.ownerShare()+r.StaffCapacity) - r.StaffWage
	text := "Bạn tự làm một mình thì vừa sức, nhưng có người phụ thì bán được nhiều hơn. Người làm phải trả lương mỗi năm, dù năm ấy ế hay đắt hàng."
	if l.work.job != nil {
		text = "Bạn vẫn đang đi làm, nên chỉ rảnh một phần thời gian cho cơ nghiệp. " + text
	}
	l.askInvestment(def.ID, content.BusinessOfferID, "Thuê người làm không?", text, "bizstaff", def.Scene,
		ChoiceOption{ID: "yes", Label: "Thuê một người làm", Risk: RiskMedium},
		ChoiceOption{ID: "no", Label: "Tự làm một mình", Risk: RiskLow})
	l.investment.decision.Figures = []DecisionFigure{
		{Label: "Thu nhập hiện nay mỗi năm", Amount: max(0, l.money.YearlyIncome)},
		{Label: "Lãi ước tính một năm vừa phải, tự làm một mình", Amount: alone * median},
		{Label: "Lãi ước tính một năm vừa phải, có người làm (đã trừ lương)", Amount: withStaff * median},
	}
}

// answerBizOffer handles the answers of the payment and staff cards.
func (l *Life) answerBizOffer(_ *Decision, kind, answer string) ([]Entry, error) {
	def := l.businessDef(l.investment.target)
	if def == nil {
		return nil, fmt.Errorf("unknown Business %q", l.investment.target)
	}
	if kind == "bizpay" {
		switch answer {
		case "capital":
			if l.money.Savings < def.Price*l.market.medianIncome {
				return nil, fmt.Errorf("savings no longer cover %q", def.ID)
			}
		case "loan":
			if l.businessLender() == nil {
				return nil, fmt.Errorf("the loan for %q is unavailable", def.ID)
			}
			l.investment.offerLoan = true
		default:
			return nil, fmt.Errorf("choice %q is not a payment", answer)
		}
		l.investment.decision = nil
		l.askBizStaff(def)
		return nil, nil
	}
	staff := 0
	if answer == "yes" {
		staff = 1
	}
	entry, err := l.openOffered(def, l.investment.offerLoan, staff)
	if err != nil {
		return nil, err
	}
	l.investment.decision, l.investment.target, l.investment.offerLoan = nil, "", false
	l.refreshInvestmentYear()
	return []Entry{entry}, nil
}

// openOffered pays for and opens the business the offer card settled on.
func (l *Life) openOffered(def *content.Business, loan bool, staff int) (Entry, error) {
	if len(l.investment.businesses) >= l.bizRules().MaxStakes || l.businessIndex(def.ID) >= 0 {
		return Entry{}, fmt.Errorf("the Life cannot open %q now", def.ID)
	}
	price := def.Price * l.market.medianIncome
	if loan {
		lender := l.businessLender()
		if lender == nil {
			return Entry{}, fmt.Errorf("the loan for %q is unavailable", def.ID)
		}
		l.money.Debt = price
		l.loan = l.newLoan(lender, l.money.Year+l.c.Life.Debt.Term)
	} else if l.money.Savings < price {
		return Entry{}, fmt.Errorf("savings no longer cover %q", def.ID)
	}
	l.addBusiness(l.openedBusiness(def, staff))
	text := "Bạn mở " + strings.ToLower(def.Title) + "."
	if staff > 0 {
		text += " Bạn thuê thêm một người làm."
	}
	return Entry{EventID: "business_open_" + def.ID, Title: def.Title, Text: text, Kind: KindSystem, Tone: content.TonePlain}, nil
}

// businessActions lists what the player can do with a business now; each choice id is dated with the year shown.
func (l *Life) businessActions(b ownedBusiness) []BusinessAction {
	r := l.bizRules()
	year := l.money.Year
	act := func(verb, title string, amount float64, gain, enabled bool) BusinessAction {
		return BusinessAction{Verb: verb, ChoiceID: investmentAction(year, "biz", verb+"."+b.ID), Title: title, Amount: amount, Gain: gain, Enabled: enabled}
	}
	var out []BusinessAction
	out = append(out, act("expand", "Mở rộng", b.stake, false, b.Size < r.LeadingSize && l.money.Savings >= b.stake))
	out = append(out, act("hire", "Thuê thêm người", r.StaffWage*l.market.medianIncome, false, b.Staff < r.StaffPerSize*b.Size))
	lender := l.businessLender()
	apart := l.apartRoles()
	loanable := b.Value * r.BorrowRatio
	out = append(out, act("borrow", "Vay thế chấp", loanable, true, lender != nil && b.Pledged == 0))
	sellTitle := "Bán"
	if l.isSmallSale(&b) {
		sellTitle = r.SmallSaleTitle
	}
	out = append(out, act("sell", sellTitle, b.Value*l.saleRate(&b), true, true))
	for _, f := range l.figures {
		if f.Alive && f.Role == content.RoleChild && f.Age >= bizEnoughAdult && !apart[f.Role] {
			out = append(out, act("heir."+fmt.Sprint(f.ID), "Giao cho "+f.Name, 0, false, b.Pledged == 0))
		}
	}
	out = append(out, act("close", "Đóng cửa", b.Value*r.CloseRecovery, true, true))
	return out
}

// chooseBusiness applies an action of the Cơ nghiệp card: "<verb>.<business id>", or "heir.<child id>.<business id>".
func (l *Life) chooseBusiness(action, arg string) ([]Entry, error) {
	r := l.bizRules()
	parts := strings.Split(arg, ".")
	verb := parts[0]
	var id, child string
	switch {
	case verb == "heir" && len(parts) == 3:
		child, id = parts[1], parts[2]
	case len(parts) == 2:
		id = parts[1]
	default:
		return nil, fmt.Errorf("invalid business action %q", action)
	}
	i := l.businessIndex(id)
	if i < 0 {
		return nil, fmt.Errorf("business action %q: the Life holds no such business", action)
	}
	b := &l.investment.businesses[i]
	entry := Entry{EventID: action, Title: b.Title, Kind: KindSystem, Tone: content.TonePlain}
	switch verb {
	case "expand":
		if b.Size >= r.LeadingSize || l.money.Savings < b.stake {
			return nil, fmt.Errorf("business action %q is unavailable", action)
		}
		b.Size++
		b.Value += b.stake
		b.Stage = l.stageName(b.Size)
		l.investment.value += b.stake
		l.changeMoney(0)
		entry.Text = "Bạn mở rộng " + strings.ToLower(b.Title) + ": giờ là " + strings.ToLower(b.Stage) + "."
		if b.Size >= r.LeadingSize {
			entry.Text += " Khi suy thoái, cơ nghiệp lớn đến thế này không dễ bị đóng cửa."
			entry.Tone = content.ToneGood
		}
	case "hire":
		if b.Staff >= r.StaffPerSize*b.Size {
			return nil, fmt.Errorf("business action %q is unavailable", action)
		}
		b.Staff++
		entry.Text = "Bạn thuê thêm một người làm cho " + strings.ToLower(b.Title) + "."
	case "borrow":
		lender := l.businessLender()
		if lender == nil || b.Pledged != 0 {
			return nil, fmt.Errorf("business action %q is unavailable", action)
		}
		amount := b.Value * r.BorrowRatio
		b.Pledged = amount
		l.money.Debt = amount
		l.loan = l.newLoan(lender, l.money.Year+l.c.Life.Debt.Term)
		l.changeMoney(0)
		entry.Text = "Bạn đem " + strings.ToLower(b.Title) + " thế chấp để vay tiền."
		entry.MoneyChange = amount
	case "sell", "close":
		rate := l.saleRate(b)
		text := "Bạn bán " + strings.ToLower(b.Title) + "."
		if verb == "sell" && l.isSmallSale(b) {
			text += " " + strings.ReplaceAll(r.SmallSaleText, "{title}", strings.ToLower(b.Title))
		}
		if verb == "close" {
			rate, text = r.CloseRecovery, "Bạn đóng cửa "+strings.ToLower(b.Title)+" và thanh lý những gì còn lại."
		}
		proceeds := b.Value * rate
		entry.Text, entry.MoneyChange = text, proceeds
		l.closeBusiness(i, proceeds)
	case "heir":
		if b.Pledged != 0 {
			return nil, fmt.Errorf("business action %q is unavailable", action)
		}
		n := slices.IndexFunc(l.figures, func(f Figure) bool {
			return fmt.Sprint(f.ID) == child && f.Alive && f.Role == content.RoleChild && f.Age >= bizEnoughAdult && !l.apartRoles()[f.Role]
		})
		if n < 0 {
			return nil, fmt.Errorf("business action %q: no such adult child", action)
		}
		f := &l.figures[n]
		f.inheritBusiness(b.BusinessHolding, 1)
		f.Attachment = min(100, f.Attachment+10)
		l.figDirty = true
		entry.Text = "Bạn giao " + strings.ToLower(b.Title) + " cho " + f.Name + "."
		l.closeBusiness(i, 0)
	default:
		return nil, fmt.Errorf("invalid business action %q", action)
	}
	l.refreshInvestmentYear()
	return []Entry{entry}, nil
}

// closeBusiness removes business i and brings in the proceeds; a loan pledged on it is paid off first.
func (l *Life) closeBusiness(i int, proceeds float64) {
	pledged := l.investment.businesses[i].Pledged
	l.removeBusiness(i)
	l.changeMoney(proceeds)
	if pledged > 0 {
		repay := min(pledged, l.money.Debt)
		l.money.Debt -= repay
		l.changeMoney(0)
	}
}

// advanceBusinesses runs a year of every business: raids, closures, the year's profit and its line.
func (l *Life) advanceBusinesses() []Entry {
	inv := &l.investment
	if len(inv.businesses) == 0 {
		return nil
	}
	r := l.bizRules()
	median := l.market.medianIncome
	random := l.workRand(l.year, bizStreamYear)
	var entries []Entry
	for i := 0; i < len(inv.businesses); {
		b := &inv.businesses[i]
		b.Years++
		if b.Dark {
			l.apply(content.StatHeat, 1)
			if random.Float64() < b.def.Raid+r.RaidHeat*float64(l.stats.Heat) {
				entries = append(entries, Entry{EventID: "business_raid", Title: b.Title, Text: "Cơ nghiệp của bạn bị khám xét và tịch thu.",
					MoneyChange: -b.Value, Kind: KindSystem, Tone: content.ToneHard})
				l.closeBusiness(i, 0)
				continue
			}
		}
		failed := random.Float64() < l.closureRisk(b)
		if failed && b.Years > 1 && !b.Trouble && len(r.Trouble) > 0 {
			// A first failed roll is a warning: one more year to turn things round or to sell.
			b.Trouble, failed = true, false
			entries = append(entries, Entry{EventID: "business_trouble", Title: b.Title, Text: l.bizLine(r.Trouble, b.Title, 4),
				Kind: KindSystem, Tone: content.ToneHard})
		} else if !failed && b.Trouble {
			b.Trouble = false
			if len(r.Recovered) > 0 {
				entries = append(entries, Entry{EventID: "business_recovered", Title: b.Title, Text: l.bizLine(r.Recovered, b.Title, 5),
					Kind: KindSystem, Tone: content.ToneGood})
			}
		}
		if failed {
			text := l.bizLine(r.FirstYearFailure, b.Title, 3)
			recovered := b.Value * r.CloseRecovery
			if b.Years > 1 {
				text = b.Title + " không trụ nổi nữa nên phải đóng cửa."
			}
			entries = append(entries, Entry{EventID: "business_closed", Title: b.Title, Text: text, MoneyChange: recovered - b.Value,
				Kind: KindSystem, Tone: content.ToneHard})
			l.closeBusiness(i, recovered)
			continue
		}
		q := math.Max(0, math.Min(1, l.baseQuality(&b.def)+0.8*(random.Float64()-0.5)))
		net := bizProfit(&b.def, q)*l.capacity(b) - r.StaffWage*float64(b.Staff)
		b.LastProfit = net * median
		l.money.YearlyIncome += b.LastProfit
		b.Tone = ""
		switch {
		case net > 0 && q >= 0.62:
			b.Tone = content.ToneGood
			entries = append(entries, Entry{EventID: "business_year", Title: b.Title, Text: l.bizLine(r.GoodYear, b.Title, 1),
				Kind: KindSystem, Tone: content.ToneGood})
		case net < 0 || q < 0.38:
			b.Tone = content.ToneHard
			entries = append(entries, Entry{EventID: "business_year", Title: b.Title, Text: l.bizLine(r.HardYear, b.Title, 2),
				Kind: KindSystem, Tone: content.ToneHard})
		}
		if net < 0 {
			b.lossYears++
			if b.lossYears >= 3 {
				entries = append(entries, Entry{EventID: "business_closed", Title: b.Title, Text: b.Title + " thua lỗ ba năm liền nên bạn đành đóng cửa.",
					MoneyChange: b.Value*r.CloseRecovery - b.Value, Kind: KindSystem, Tone: content.ToneHard})
				l.closeBusiness(i, b.Value*r.CloseRecovery)
				continue
			}
		} else {
			b.lossYears = 0
		}
		i++
	}
	return entries
}
