package engine

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"cestlavie/server/content"
)

// Cơ nghiệp (ADR 0012, fourth arc): a business is found through the plan row "Tìm hiểu việc khởi nghiệp", which
// schedules the business_offer card; the card lists the types that fit the Life, then asks how to pay and whether to
// hire. A running business is changed through the actions of the Cơ nghiệp card (expand, shrink, borrow, sell, hand
// over, close). Its Scale grows and shrinks by factors and its valuation reads its profit (ADR 0021). Every number is
// content (BusinessRules and the type's own fields).

const (
	bizTypePrefix  = "biz_type_"
	bizStreamYear  = 0xe5baa29d // the yearly roll of every business
	bizStreamGrow  = 0x3e8a51d7 // the roll of a Mở rộng that may fall short
	bizStreamLeap  = 0x9d2c5680 // a Venture's yearly leap and Funding round
	bizRoundID     = "business_round"
	bizRoundAccept = "business_round_accept"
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
	Reason                string // why it cannot be used now (empty when Enabled)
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
	if b.braced {
		risk *= r.ShrinkClosure
	}
	if b.Fund > 0 {
		risk *= r.Venture.RunwayClosure
	}
	leading := b.Scale >= r.LeadingScale
	if leading {
		risk *= r.LeadingClosure
	} else if l.recession() {
		risk *= r.RecessionClosure
	}
	return math.Max(0.005, math.Min(0.6, risk))
}

// ownerShare is how much of the owner's time one business it runs itself gets: all of it, or part of it beside a
// job, shared out among every business the owner runs itself (extra counts one about to open). An owner of four
// shops does not work four full days (2026-11-30: a founder with a job and four businesses worked 2.4 people's time).
func (l *Life) ownerShare(extra int) float64 {
	hours := 1.0
	if l.work.job != nil && !l.work.retired {
		hours = l.bizRules().PartTime
	}
	run := extra
	for _, b := range l.investment.businesses {
		if !b.Managed {
			run++
		}
	}
	return hours / float64(max(1, run))
}

func (l *Life) capacity(b *ownedBusiness) float64 {
	own := l.ownerShare(0)
	if b.Managed {
		own = 1 // a hired manager works full time
	}
	return own + l.bizRules().StaffCapacity*float64(b.Staff)
}

// marketDepth is the depth of the capital market where the Life lives now (0: none, or private business banned).
func (l *Life) marketDepth() float64 {
	if l.c.Investment.PrivateBanned(l.terr.ID, l.year) {
		return 0
	}
	return l.c.Investment.MarketDepth(l.terr.ID, l.year)
}

func bizProfit(def *content.Business, quality float64) float64 {
	if len(def.Profit) < 2 {
		return 0
	}
	return def.Profit[0] + (def.Profit[1]-def.Profit[0])*quality
}

func (l *Life) stageName(scale float64) string {
	name := ""
	for _, st := range l.bizRules().Stages {
		if scale+1e-9 >= st.From {
			name = st.Name
		}
	}
	return name
}

// setScale sets a business's Scale with the staff and stage name that follow from it.
func (l *Life) setScale(b *BusinessHolding, scale float64) {
	b.Scale = max(1, scale)
	b.Staff = int(math.Round(l.bizRules().StaffPerScale * (b.Scale - 1)))
	b.Stage = l.stageName(b.Scale)
}

// revalue sets a business's Valuation, the highest of its book, its average profit times the type's multiple and
// the mark of its last Funding round, and the Life's value as its Owner share of it. The change is a gain or loss of
// net worth, not of savings. A Venture's multiple follows the depth of the capital market and falls in a recession.
func (l *Life) revalue(b *ownedBusiness) {
	r := l.bizRules()
	m := b.def.Multiple
	if m == 0 {
		m = r.ProfitMultiple
	}
	if b.Venture {
		m = r.ProfitMultiple + max(0, m-r.ProfitMultiple)*l.marketDepth()
		if l.recession() {
			m *= r.Venture.RecessionMultiple
		}
	}
	floor := math.Max(b.book, b.Scale*r.ScaleValue*l.unitPrice(b))
	b.Valuation = math.Max(math.Max(floor, m*math.Max(0, b.avgProfit)), b.roundMark)
	l.setValue(b, b.Valuation*b.OwnerShare)
}

// unitPrice is the opening price of the business's type today: the price of one unit of Scale.
func (l *Life) unitPrice(b *ownedBusiness) float64 { return b.def.Price * l.bizMedian(b) }

// expandCost is what Mở rộng costs: business_rules.expand_cost x the Scale it adds x the price of a unit of Scale.
func (l *Life) expandCost(b *ownedBusiness) float64 {
	r := l.bizRules()
	return r.ExpandCost * (r.ExpandFactor - 1) * b.Scale * l.unitPrice(b)
}

// stageLine is " Giờ là <stage>." when the stage name changed from before, else "".
func stageLine(before string, b *ownedBusiness) string {
	if b.Stage == before {
		return ""
	}
	return " Giờ là " + strings.ToLower(b.Stage) + "."
}

// setValue changes a business's value and the net worth with it, leaving savings as they are.
func (l *Life) setValue(b *ownedBusiness, v float64) {
	d := v - b.Value
	if d == 0 {
		return
	}
	b.Value = v
	l.investment.value += d
	l.money.NetWorth += d
	l.changeMoney(0)
}

// shrinkBy divides a business's Scale by the expansion factor (never below 1): the part let go leaves its value and
// book, and recovery of it comes back as money. It returns the money that came back and the value lost.
func (l *Life) shrinkBy(b *ownedBusiness, recovery float64) (back, lost float64) {
	scale := max(1, b.Scale/l.bizRules().ExpandFactor)
	part := 1 - scale/b.Scale
	lost = b.Value * part
	b.book *= 1 - part
	b.avgProfit *= 1 - part
	b.roundMark *= 1 - part
	b.Valuation *= 1 - part
	l.setValue(b, b.Value-lost)
	back = lost * recovery
	l.changeMoney(back)
	l.setScale(&b.BusinessHolding, scale)
	return back, lost
}

// bizProfitYears is how many past years of profit a business shows.
const bizProfitYears = 10

// failureDebt is what a failed shop still owes its suppliers, landlord and workers: business_rules.failure.debt x its
// Scale x its type's opening price, the owner's part of it.
func (l *Life) failureDebt(b *ownedBusiness) float64 {
	return l.bizRules().Failure.Debt * b.Scale * l.unitPrice(b) * b.OwnerShare
}

// liquidation is what closing a business brings: its book at the closure rate, and part of an expansion paid the
// year before.
func (l *Life) liquidation(b *ownedBusiness) (float64, bool) {
	r := l.bizRules()
	v := b.book * r.CloseRecovery
	refund := b.expandCost > 0 && l.year-b.scaledYear <= 1
	if refund {
		v += b.expandCost * r.ExpandRefund
	}
	return v * b.OwnerShare, refund
}

func (l *Life) bizLine(lines []string, title string, salt int) string {
	if len(lines) == 0 {
		return title
	}
	line := strings.ReplaceAll(lines[int(mix(l.seed, l.year, uint64(salt))%uint64(len(lines)))], "{title}", strings.ToLower(title))
	if r, n := utf8.DecodeRuneInString(line); r != utf8.RuneError { // a line that opens with {title} still opens a sentence
		line = string(unicode.ToUpper(r)) + line[n:]
	}
	return line
}

// openedBusiness builds the holding of a business the Life has just opened.
func (l *Life) openedBusiness(def *content.Business, staff int) ownedBusiness {
	stake := def.Price * l.market.medianIncome
	b := ownedBusiness{def: *def, book: stake, BusinessHolding: BusinessHolding{ID: def.ID, Title: def.Title, Dark: def.Dark, Value: stake,
		OwnerShare: 1, Valuation: stake, Venture: def.Venture()}}
	scale := 1.0
	if staff > 0 {
		scale = l.bizRules().HireScale
	}
	l.setScale(&b.BusinessHolding, scale)
	return b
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
	var past, fit, venture, open, dark []*content.Business
	for i := range l.c.Investment.Businesses {
		def := &l.c.Investment.Businesses[i]
		if !l.bizFits(def) {
			continue
		}
		switch years, _ := l.tradeShare(def); {
		case l.investment.pastBusinesses[def.ID] > 0:
			past = append(past, def)
		case def.Dark:
			if l.stats.Heat >= r.DarkOfferHeat || l.stats.Underworld >= r.DarkOfferHeat {
				dark = append(dark, def)
			}
		case years > 0:
			fit = append(fit, def)
		case def.Venture():
			venture = append(venture, def)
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
	shuffle(venture)
	// A business the Life once owned leads, then the trade it knows, then one dark type if its ties call for it,
	// then one Venture the Life qualifies for (the only road to a large company; a playtest of 2026-11-30 asked
	// seven times and never saw the online marketplace), then whatever else fits.
	list := append(past, fit...)
	if len(dark) > 0 {
		list = append(list, dark[0])
	}
	if len(venture) > 0 {
		list = append(list, venture[0])
		open = append(open, venture[1:]...)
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
		if owned := l.investment.pastBusinesses[def.ID]; owned > 0 {
			detail += fmt.Sprintf(" Bạn từng làm chủ một cơ sở như thế trong %d năm.", owned)
		} else if years > 0 {
			detail += fmt.Sprintf(" Bạn đã có %d năm kinh nghiệm trong nghề.", years)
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
	own := l.ownerShare(1)
	alone := bizProfit(def, q) * own
	withStaff := bizProfit(def, q)*(own+r.StaffCapacity) - r.StaffWage
	text := "Bạn tự làm một mình thì vừa sức, nhưng có người phụ thì bán được nhiều hơn. Người làm phải trả lương mỗi năm, dù năm ấy ế hay đắt hàng."
	if def.Dark { // a racket has hands to pay, not shop help (2026-12-02 playtest)
		text = "Bạn tự lo một mình thì vừa sức, nhưng có thêm tay chân thì kiếm được nhiều hơn. Người theo bạn phải được trả công mỗi năm, dù năm ấy êm hay động."
	}
	// The line follows the figures below it: when the wage eats more than the extra hands bring in, it says so
	// (2026-12-02 playtest: "kiếm được nhiều hơn" above 322 alone against 204 with staff).
	if withStaff <= alone {
		text = "Có người phụ thì làm được nhiều việc hơn, nhưng với sức bán hiện giờ, tiền lương trả cho người làm còn nhiều hơn phần lãi họ mang lại."
		if def.Dark {
			text = "Có thêm tay chân thì lo được nhiều việc hơn, nhưng với mối làm ăn hiện giờ, tiền công trả cho người theo bạn còn nhiều hơn phần họ kiếm thêm được."
		}
	}
	if len(l.investment.businesses) > 0 {
		text = "Bạn còn phải chia thời gian cho những cơ nghiệp đang có. " + text
	}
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
	// locked turns an action off with the first reason that applies.
	locked := func(a BusinessAction, reasons ...string) BusinessAction {
		for _, why := range reasons {
			if why != "" {
				a.Enabled, a.Reason = false, why
				return a
			}
		}
		return a
	}
	when := func(cond bool, why string) string {
		if cond {
			return why
		}
		return ""
	}
	var out []BusinessAction
	scaled := when(b.scaledYear == year, r.Locked.ScaledThisYear)
	pocket := max(0, l.expandCost(&b)-b.Fund) // the fund pays first, the savings the rest
	out = append(out, locked(act("expand", "Mở rộng", pocket, false, true), when(b.Scale >= r.ExpandMax, r.Locked.TooLarge), scaled,
		when(l.money.Savings < pocket, r.Locked.NoSavings)))
	back := b.Value * (1 - 1/min(r.ExpandFactor, b.Scale)) * r.ShrinkRecovery
	out = append(out, locked(act("shrink", "Thu hẹp", back, true, true), when(b.Scale <= 1, r.Locked.Smallest), scaled))
	lender := l.businessLender()
	apart := l.apartRoles()
	loanable := b.Value * r.BorrowRatio
	out = append(out, locked(act("borrow", "Vay thế chấp", loanable, true, true), when(l.pledged(&b), r.Locked.Pledged),
		when(l.money.Debt != 0 || l.pendingDebt != "", r.Locked.InDebt), when(lender == nil, r.Locked.NoLender)))
	if b.Managed && l.farAway(&b) {
		out = append(out, locked(act("manage", "Tự trông coi lại", 0, false, true), r.Locked.FarAway))
	} else if b.Managed {
		out = append(out, act("manage", "Tự trông coi lại", 0, false, true))
	} else {
		out = append(out, act("manage", "Thuê người quản lý", 0, false, true))
	}
	sellTitle := "Bán"
	if l.isSmallSale(&b) {
		sellTitle = r.SmallSaleTitle
	}
	out = append(out, act("sell", sellTitle, b.Value*l.saleRate(&b), true, true))
	for _, f := range l.figures {
		if f.Alive && f.Role == content.RoleChild && f.Age >= bizEnoughAdult && !apart[f.Role] {
			out = append(out, locked(act("heir."+fmt.Sprint(f.ID), "Giao cho "+f.Name, 0, false, true), when(l.pledged(&b), r.Locked.Pledged)))
		}
	}
	closing, _ := l.liquidation(&b)
	out = append(out, act("close", "Đóng cửa", closing, true, true))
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
		year := l.money.Year
		cost := l.expandCost(b)
		fund := min(b.Fund, cost)
		pocket := cost - fund
		if b.scaledYear == year || l.money.Savings < pocket || b.Scale >= r.ExpandMax {
			return nil, fmt.Errorf("business action %q is unavailable", action)
		}
		before := b.Stage
		leading := b.Scale >= r.LeadingScale
		step, lines := r.ExpandFactor, r.Expanded
		if l.workRand(year, bizStreamGrow^uint64(i)).Float64() < r.ExpandShortfall {
			step, lines = 1+(r.ExpandFactor-1)/2, r.ExpandedShort
		}
		b.Fund -= fund // the investors' money turns into the business's own: its book does not change
		if pocket > 0 {
			// The owner's money goes in at the valuation: with investors, the Owner share grows by what it adds.
			b.OwnerShare = (b.OwnerShare*b.Valuation + pocket) / (b.Valuation + pocket)
			b.Valuation += pocket
			b.book += pocket
			b.Value += pocket
			l.investment.value += pocket
			l.changeMoney(0)
			entry.MoneyChange = -pocket
		}
		b.scaledYear, b.expandCost = year, cost
		l.setScale(&b.BusinessHolding, b.Scale*step)
		entry.Text = l.bizLine(lines, b.Title, 6) + stageLine(before, b)
		if !leading && b.Scale >= r.LeadingScale {
			entry.Text += " Khi suy thoái, cơ nghiệp lớn đến thế này không dễ bị đóng cửa."
			entry.Tone = content.ToneGood
		}
		if fame := l.founderFame(b); len(fame) > 0 {
			entry.Text += " " + fame[0].Text
			entry.Tone = content.ToneGood
		}
	case "shrink":
		if b.scaledYear == l.money.Year || b.Scale <= 1 {
			return nil, fmt.Errorf("business action %q is unavailable", action)
		}
		before := b.Stage
		back, _ := l.shrinkBy(b, r.ShrinkRecovery)
		b.scaledYear, b.expandCost, b.braced = l.money.Year, 0, true
		entry.Text = l.bizLine(r.Shrunk, b.Title, 7) + stageLine(before, b)
		entry.MoneyChange = back
	case "manage":
		b.Managed = !b.Managed
		line := r.Manager.Returned
		if b.Managed {
			line = r.Manager.Hired
		}
		entry.Text = l.bizLine([]string{line}, b.Title, 9)
	case "borrow":
		lender := l.businessLender()
		if lender == nil || l.pledged(b) {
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
			text = "Bạn đóng cửa " + strings.ToLower(b.Title) + " và thanh lý những gì còn lại."
		}
		proceeds := b.Value * rate
		if verb == "close" {
			proceeds, _ = l.liquidation(b)
		}
		entry.Text, entry.MoneyChange = text, proceeds
		l.closeBusiness(i, proceeds)
	case "heir":
		if l.pledged(b) {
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

// sellBusinessesLeftBehind sells, before a move to another Territory, every business the Life runs itself: a
// business runs on the market of the Territory it stands in, and the Life leaves it (2026-11-30 playtest: a café
// in Vietnam earned US profits once its owner had moved to the US). A business under a hired manager stays where
// it is and keeps that market's incomes and prices (fourth playtest of 2026-11-30: a leading software company was
// sold on the way to the US with no say).
func (l *Life) sellBusinessesLeftBehind(entry *Entry) {
	for i := 0; i < len(l.investment.businesses); {
		b := &l.investment.businesses[i]
		if b.Managed && !b.Dark {
			if b.terr == nil {
				b.terr = l.terr
			}
			entry.Text += " " + l.bizLine([]string{l.bizRules().Manager.Abroad}, b.Title, 9)
			i++
			continue
		}
		entry.Text += " Trước khi đi, bạn bán lại " + strings.ToLower(b.Title) + " vì không có ai trông coi thay."
		l.closeBusiness(i, b.Value*l.saleRate(b))
	}
}

// bizScale is the Scale of the largest business held (0 without one).
func (l *Life) bizScale() float64 {
	top := 0.0
	for i := range l.investment.businesses {
		top = max(top, l.investment.businesses[i].Scale)
	}
	return top
}

// bizValue is the value of the most valuable business the Life holds, in years of its market's median income.
func (l *Life) bizValue() float64 {
	top := 0.0
	for i := range l.investment.businesses {
		b := &l.investment.businesses[i]
		if m := l.bizMedian(b); m > 0 {
			top = max(top, b.Value/m)
		}
	}
	return top
}

// brightBusinesses counts the businesses the Life holds that are not dark.
func (l *Life) brightBusinesses() int {
	n := 0
	for i := range l.investment.businesses {
		if def := l.businessDef(l.investment.businesses[i].ID); def != nil && !def.Dark {
			n++
		}
	}
	return n
}

// bizMedian is the median income of the market a business works in this year.
func (l *Life) bizMedian(b *ownedBusiness) float64 {
	if b.terr == nil || b.terr == l.terr {
		return l.market.medianIncome
	}
	return economyAt(b.terr, l.year, l.worldLine).market().medianIncome
}

// farAway reports whether a business stands in a Territory the Life has left.
func (l *Life) farAway(b *ownedBusiness) bool { return b.terr != nil && b.terr != l.terr }

// pledged reports whether a loan still rests on b: a pledge ends with the debt it secured (2026-11-30 playtest: a
// repaid mortgage kept the business locked for borrowing and inheritance for good).
func (l *Life) pledged(b *ownedBusiness) bool { return b.Pledged != 0 && l.money.Debt > 0 }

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
	if l.money.Debt <= 0 { // the loan is paid: every pledge is released
		for i := range inv.businesses {
			inv.businesses[i].Pledged = 0
		}
	}
	r := l.bizRules()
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
		laidOff := false
		if lay := random.Float64(); l.recession() && b.Scale >= r.ShrinkFrom && b.Scale < r.LeadingScale && lay < r.Layoff.Odds {
			// A recession cuts the staff of a business that is not a leading firm.
			laidOff = true
			back, lost := l.shrinkBy(b, r.CloseRecovery)
			entries = append(entries, Entry{EventID: "business_layoff", Title: b.Title, Text: l.bizLine(r.Layoff.Lines, b.Title, 10),
				MoneyChange: back - lost, Kind: KindSystem, Tone: content.ToneHard})
		}
		failed := random.Float64() < l.closureRisk(b)
		b.braced = false
		if failed && b.Scale >= r.ShrinkFrom && b.Trouble {
			// A second failed roll in a row of a large business is a bankruptcy.
			value := b.Value
			recovered, owed := 0.0, 0.0
			text := l.bizLine(r.Failure.Bankrupt, b.Title, 11)
			if b.Scale < r.LimitedFrom { // not yet a company: the owner answers for its debts
				recovered, _ = l.liquidation(b)
				owed = l.failureDebt(b)
				text += " " + r.Failure.DebtText
			}
			entries = append(entries, Entry{EventID: "business_bankrupt", Title: b.Title, Text: text, MoneyChange: recovered - owed - value,
				Kind: KindSystem, Tone: content.ToneHard})
			l.closeBusiness(i, recovered-owed)
			continue
		}
		shrunk := failed && b.Scale >= r.ShrinkFrom || laidOff
		// struck: the year already brought the business a hard line (shrunk, in trouble); it is not also a good year
		// (2026-12-01 playtest: "hụt hơi, phải cho bớt người nghỉ" and "đắt hàng" in the same year).
		struck := shrunk
		if failed && b.Scale >= r.ShrinkFrom {
			// A large business does not close on one bad roll: it shrinks to fit the custom it still has, and is in
			// trouble: a second failed roll in a row is a bankruptcy.
			failed = false
			b.Trouble = true
			back, lost := l.shrinkBy(b, r.CloseRecovery)
			entries = append(entries, Entry{EventID: "business_shrunk", Title: b.Title, Text: l.bizLine(r.ForcedShrink, b.Title, 8),
				MoneyChange: back - lost, Kind: KindSystem, Tone: content.ToneHard})
		} else if failed && b.Years > 1 && !b.Trouble && len(r.Trouble) > 0 {
			// A first failed roll is a warning: one more year to turn things round or to sell.
			b.Trouble, failed, struck = true, false, true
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
			if b.Years > 1 {
				lines := r.ClosedAfter.Plain
				switch b.Tone { // last year's result: a closure after a good year names what broke it
				case content.ToneGood:
					lines = r.ClosedAfter.Good
				case content.ToneHard:
					lines = r.ClosedAfter.Hard
				}
				text = l.bizLine(lines, b.Title, 3)
			}
			recovered, refund := l.liquidation(b)
			if refund {
				text += " " + r.RefundText
			}
			owed := 0.0
			if b.Scale < r.LimitedFrom {
				owed = l.failureDebt(b)
				text += " " + r.Failure.DebtText
			}
			entries = append(entries, Entry{EventID: "business_closed", Title: b.Title, Text: text, MoneyChange: recovered - owed - b.Value,
				Kind: KindSystem, Tone: content.ToneHard})
			l.closeBusiness(i, recovered-owed)
			continue
		}
		q := math.Max(0, math.Min(1, l.baseQuality(&b.def)+0.8*(random.Float64()-0.5)))
		if b.Managed {
			q = math.Max(0, q-r.Manager.QualityCut)
		}
		net := bizProfit(&b.def, q)*l.capacity(b) - r.StaffWage*float64(b.Staff)
		whole := net * l.bizMedian(b)
		if b.Years <= 1 {
			b.avgProfit = whole
		} else {
			b.avgProfit += r.ProfitSmoothing * (whole - b.avgProfit)
		}
		if whole < 0 && b.Fund > 0 { // the investors' money pays the losses while it lasts
			paid := min(b.Fund, -whole)
			b.Fund -= paid
			b.book = math.Max(0, b.book-paid)
			whole += paid
		}
		if whole < 0 && b.Scale >= r.LimitedFrom { // a company pays its losses out of its own book, not the owner's pocket
			b.book = math.Max(0, b.book+whole)
			whole = 0
		}
		own := whole * b.OwnerShare
		if b.Managed && own > 0 {
			own *= 1 - r.Manager.Fee
		}
		b.LastProfit = own
		// A fresh slice each year: a copied holding (an heir's) never shares the history's array.
		b.Profits = append(slices.Clone(b.Profits[max(0, len(b.Profits)-bizProfitYears+1):]), own)
		l.money.YearlyIncome += own
		b.Tone = ""
		good, hard := r.GoodYear, r.HardYear
		if len(b.def.GoodYear) > 0 {
			good = b.def.GoodYear
		}
		if len(b.def.HardYear) > 0 {
			hard = b.def.HardYear
		}
		switch {
		case net > 0 && q >= 0.62 && !struck:
			b.Tone = content.ToneGood
			entries = append(entries, Entry{EventID: "business_year", Title: b.Title, Text: l.bizLine(good, b.Title, 1),
				Kind: KindSystem, Tone: content.ToneGood})
		case net < 0 || q < 0.38:
			b.Tone = content.ToneHard
			entries = append(entries, Entry{EventID: "business_year", Title: b.Title, Text: l.bizLine(hard, b.Title, 2),
				Kind: KindSystem, Tone: content.ToneHard})
		}
		if net < 0 {
			b.lossYears++
			if b.lossYears >= 3 && b.Scale >= r.ShrinkFrom {
				b.lossYears = 0
				back, lost := l.shrinkBy(b, r.CloseRecovery)
				entries = append(entries, Entry{EventID: "business_shrunk", Title: b.Title, Text: b.Title + " thua lỗ ba năm liền nên bạn phải thu hẹp lại.",
					MoneyChange: back - lost, Kind: KindSystem, Tone: content.ToneHard})
			} else if b.lossYears >= 3 {
				recovered, _ := l.liquidation(b)
				entries = append(entries, Entry{EventID: "business_closed", Title: b.Title, Text: b.Title + " thua lỗ ba năm liền nên bạn đành đóng cửa.",
					MoneyChange: recovered - b.Value, Kind: KindSystem, Tone: content.ToneHard})
				l.closeBusiness(i, recovered)
				continue
			}
		} else {
			b.lossYears = 0
		}
		if b.Venture {
			entries = append(entries, l.advanceVenture(i, shrunk)...)
		}
		before := b.Value
		l.revalue(b)
		// A valuation that leaps (a firm first valued at its profit times its multiple) says so: net worth twelve times
		// higher with no line was read as a bug (2026-12-02 playtest; the user chose to keep ADR 0021's valuation).
		if before > 0 && b.Value >= 3*before {
			entries = append(entries, Entry{EventID: "business_valued", Title: b.Title, MoneyChange: b.Value - before,
				Text: b.Title + " làm ăn có lãi nên được định giá theo số lời nó làm ra mỗi năm. Phần của bạn trong cơ nghiệp giờ đã đáng giá gấp mấy lần năm trước.",
				Kind: KindSystem, Tone: content.ToneGood})
		}
		entries = append(entries, l.founderFame(b)...)
		i++
	}
	return entries
}

// founderFame gives the founder of a business that has first reached business_rules.founder.scale its Renown, once,
// with the ledger line (nil otherwise).
func (l *Life) founderFame(b *ownedBusiness) []Entry {
	f := &l.bizRules().Founder
	if b.famed || b.Scale < f.Scale {
		return nil
	}
	b.famed = true
	l.apply(content.StatRenown, f.Renown)
	return []Entry{{EventID: "business_founder", Title: b.Title, Text: l.bizLine([]string{f.Line}, b.Title, 12),
		Kind: KindSystem, Tone: content.ToneGood}}
}

// roundOffer is the Funding round on screen: the business and its terms.
type roundOffer struct {
	id                string
	pre, raise, share float64
}

// advanceVenture runs a Venture's year after its profit: the round mark decays, the Scale may leap (not in a year it
// shrank or did badly, and less in a recession), and a leap or a good year may bring investors: the business_round
// card, shown at the end of the first year without another card.
func (l *Life) advanceVenture(i int, shrunk bool) []Entry {
	v := &l.bizRules().Venture
	b := &l.investment.businesses[i]
	b.roundMark *= 1 - v.RoundDecay
	depth := l.marketDepth()
	odds := depth
	if depth == 0 {
		odds = v.NoMarketDepth
	}
	if l.recession() {
		odds *= v.RecessionLeap
	}
	random := l.workRand(l.year, bizStreamLeap^uint64(i))
	var out []Entry
	leaped := false
	for _, leap := range v.Leaps {
		if !shrunk && b.Tone != content.ToneHard && random.Float64() < leap.Odds*odds {
			before := b.Stage
			l.setScale(&b.BusinessHolding, b.Scale*leap.Factor)
			leaped = true
			out = append(out, Entry{EventID: "business_leap", Title: b.Title,
				Text: l.bizLine(v.Leaped, b.Title, 10) + stageLine(before, b), Kind: KindSystem, Tone: content.ToneGood})
			break
		}
	}
	round := v.RoundOdds * depth
	if l.recession() {
		round *= v.RecessionRound
	}
	if l.roundDue != "" && l.year-l.roundDueYear > 2 {
		l.roundDue = "" // investors do not wait for ever
	}
	if l.roundDue == "" && depth > 0 && b.OwnerShare >= v.MinShare && (leaped || b.Tone == content.ToneGood) && random.Float64() < round {
		l.roundDue, l.roundDueYear = b.ID, l.year
	}
	return out
}

// roundCard builds the business_round card when a Venture's Funding round is due this year (nil otherwise).
func (l *Life) roundCard() *Decision {
	id := l.roundDue
	if id == "" {
		return nil
	}
	l.roundDue = ""
	ev := l.c.Event(bizRoundID)
	i := l.businessIndex(id)
	if ev == nil || i < 0 || l.year-l.roundDueYear > 2 || l.c.Investment.PrivateBanned(l.terr.ID, l.year) {
		return nil
	}
	v := &l.bizRules().Venture
	b := &l.investment.businesses[i]
	pre := b.Valuation * v.RoundPremium
	post := pre / (1 - v.RoundShare)
	offer := &roundOffer{id: id, pre: pre, raise: post - pre, share: b.OwnerShare * (1 - v.RoundShare)}
	l.pendingRound = offer
	d := l.decisionOf(ev, l.picture(ev.Scene))
	d.Text += fmt.Sprintf(" Họ muốn %d%% của %s; phần của bạn sẽ còn %d%%.", int(math.Round(100*v.RoundShare)),
		strings.ToLower(b.Title), int(math.Round(100*offer.share)))
	d.Figures = []DecisionFigure{{Label: "Định giá cơ nghiệp trước vòng gọi vốn", Amount: pre}, {Label: "Tiền nhà đầu tư rót vào cơ nghiệp", Amount: offer.raise}}
	return d
}

// chooseRound answers the business_round card. Accepting puts the money into the business, cuts the Owner share and
// marks the valuation at the round's post-money value; the money never goes to the Life.
func (l *Life) chooseRound(choiceID string) ([]Entry, error) {
	ev := l.c.Event(bizRoundID)
	n := slices.IndexFunc(ev.Choices, func(c content.Choice) bool { return c.ID == choiceID })
	if n < 0 {
		return nil, fmt.Errorf("choice %q does not belong to card %q", choiceID, bizRoundID)
	}
	offer := l.pendingRound
	l.pendingRound = nil
	entries := []Entry{l.resolve(ev.ID, "", ev.Choices[n].Outcomes, true)}
	if i := l.businessIndex(offer.id); choiceID == bizRoundAccept && i >= 0 {
		v := &l.bizRules().Venture
		b := &l.investment.businesses[i]
		b.OwnerShare = offer.share
		b.Fund += offer.raise
		b.book += offer.raise
		b.roundMark = offer.pre + offer.raise
		l.setScale(&b.BusinessHolding, b.Scale*v.RoundGrowth)
		l.revalue(b)
		entries = append(entries, l.founderFame(b)...)
		entries = append(entries, Entry{EventID: "business_round_taken", Title: b.Title, Text: l.bizLine(v.Accepted, b.Title, 11),
			Kind: KindSystem, Tone: content.ToneGood})
	}
	l.finishChoice()
	return entries, nil
}
