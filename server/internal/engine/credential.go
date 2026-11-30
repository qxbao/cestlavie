package engine

import (
	"fmt"

	"cestlavie/server/content"
)

const studyCredentialAction = "study_credential"

type CredentialView struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Recognised bool   `json:"recognised"`
	Forged     bool   `json:"forged,omitempty"`
}

func (l *Life) setWorkEnv(env *content.Env) {
	if l.work.job != nil {
		env.Occupation, env.OccupationKind = l.work.job.ID, l.work.job.Kind
		env.OccupationYears = max(0, env.Year-l.work.hired+1)
	}
	if len(l.credentials) != 0 {
		env.Credentials = make(map[string]bool, len(l.credentials))
		env.Held = make(map[string]bool, len(l.credentials))
		for id := range l.credentials {
			env.Credentials[id] = l.c.Credential(id).Recognised(*env)
			env.Held[id] = true
		}
	}
}

func (l *Life) grantCredential(id string, forged bool) {
	if l.credentials == nil {
		l.credentials = make(map[string]bool)
	}
	if previous, held := l.credentials[id]; !held || previous {
		l.credentials[id] = forged
	}
}

func (l *Life) acquireCredential(year int, method, id string) ([]Entry, error) {
	c := l.c.Credential(id)
	env := l.workEnv(year)
	if c == nil || c.Academic || env.Age < 14 || !c.Recognised(env) {
		return nil, fmt.Errorf("Credential %q is unavailable", id)
	}
	forged, held := l.credentials[id]
	dark := method == "buy" || method == "forge"
	if held && (!forged || dark) {
		return nil, fmt.Errorf("Credential %q is already held", id)
	}
	if year == l.credentialYear {
		return nil, fmt.Errorf("the Life has already applied for a Credential this year")
	}
	if method == studyCredentialAction && !c.CanStudy(env) {
		return nil, fmt.Errorf("the Life has yet to qualify for %q by studying", id)
	}
	if (method == "night_school" || dark) && env.Age < adultAge {
		return nil, fmt.Errorf("this Credential route requires an adult Life")
	}
	e := Entry{EventID: "credential_earned", Title: c.Name, Text: "Bạn nhận được văn bằng."}
	var cost float64
	switch method {
	case "night_school":
		cost = c.Tuition
	case "buy":
		cost = 1.5 * c.Tuition
		e.Text = "Bạn bỏ tiền mua được một tấm văn bằng."
	case "forge":
		cost = 0.6 * c.Tuition
		e.Text = "Bạn có trong tay một tấm văn bằng giả."
	}
	cost *= l.market.medianIncome
	if l.money.Savings < cost {
		return nil, fmt.Errorf("insufficient Money for %q", id)
	}
	l.credentialYear = year
	if cost != 0 {
		l.changeMoney(-cost)
		e.MoneyChange = -cost
	}
	if dark {
		exposure := 0.35 - float64(env.Skills["deception"])/500
		if method == "forge" {
			exposure += 0.15
		}
		if l.workRand(year, 0x4f1bbcdc6764b283).Float64() < exposure {
			e.EventID, e.Text = "credential_exposed", "Chuyện bạn chạy giấy tờ gian dối bị phát giác."
			l.apply(content.StatHeat, 12)
			e.Effects = []Effect{{Stat: content.StatHeat, Delta: 12}}
			return []Entry{e}, nil
		}
	}
	l.grantCredential(id, method == "forge")
	return []Entry{e}, nil
}
