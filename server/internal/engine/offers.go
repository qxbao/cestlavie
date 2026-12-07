package engine

import (
	"fmt"
	"strings"

	"cestlavie/server/content"
)

// Sentences and Offers (ADR 0022): the Afterlife, not the Soul, decides where the Soul goes. A Sentence moves it at
// once; an Offer is a card the Soul may accept or decline, and a declined Offer comes again after its interval. The
// rebirth Offer is forced on the Soul after too many declines.

// Answers of an Offer card.
const (
	OfferAccept  = "accept"
	OfferDecline = "decline"
)

// Offer kinds, the prefix of an Offer's key.
const (
	offerRebirth = "rebirth"
	offerAbide   = "abide"
	offerMove    = "move:"   // + the target Realm: an Offer of the Realm
	offerErrand  = "errand:" // + the target Realm: an Offer of the Role's rank
	offerReturn  = "return"  // the way back to the Role's Realm after an errand
)

// offerPending is the Offer waiting for an answer.
type offerPending struct {
	key      string
	to       string // the Realm it leads to (moves, errands and the way back)
	decision *Decision
}

// sentence moves the Soul by the first Sentence of its Realm whose condition holds, unless a bribe deferred it. It
// reports the entries of the move (none when the Soul stays).
func (a *Afterlife) sentence() []Entry {
	if a.year < a.deferUntil {
		return nil
	}
	env := a.env()
	for i := range a.realm.Moves {
		m := &a.realm.Moves[i]
		if m.Kind != content.MoveSentence || !m.Holds(env) {
			continue
		}
		a.enter(m.To)
		return []Entry{
			{EventID: "sentence", Kind: KindSystem, Tone: content.ToneHard, Text: m.Text},
			{EventID: "arrival", Title: a.realm.Name, Text: a.realm.Text},
		}
	}
	return nil
}

// due reports whether the Offer of that key may be made this year: never made before, its interval run out since it
// was last made, or hastened by a spend.
func (a *Afterlife) due(key string, interval int) bool {
	if a.hasten == key {
		return true
	}
	last, ok := a.offerLast[key]
	return !ok || a.year-last >= interval
}

// reigning reports whether the Soul sits at the top of its Role's ladder.
func (a *Afterlife) reigning() bool { return a.role != nil && a.role.Top(a.rank) }

// offerCard raises the Offer of the year, if one is due: Abiding first, then a move (a Realm's, a rank's errand or
// the way back from one), then rebirth. A rebirth Offer declined too often is forced instead: the Afterlife ends at
// a forced Gate. It reports whether the year ends on a card or on the forced Gate.
func (a *Afterlife) offerCard(y *Year) bool {
	env := a.env()
	t := &a.c.Afterlife.Texts
	decline := ChoiceOption{ID: OfferDecline, Label: t.OfferDecline}
	ask := func(key, to, title, text, label string) bool {
		if a.hasten == key {
			a.hasten = ""
		}
		a.offerLast[key] = a.year
		no := decline
		if key == offerAbide && t.AbideDecline != "" {
			no.Label = t.AbideDecline
		}
		d := &Decision{EventID: "offer:" + key, Title: title, Text: text, Picture: a.picture(nil),
			Choices: []ChoiceOption{{ID: OfferAccept, Label: label}, no}}
		a.offer = &offerPending{key: key, to: to, decision: d}
		a.status = Deciding
		y.Decision = d
		a.seal(y)
		a.cur = y
		return true
	}

	// Abiding: from the Realm, or from a reigning throne.
	inRealm := a.year - a.realmSince                      // years in the current Realm, the arrival year included
	ready := func(key string, after, interval int) bool { // a spend brings a hastened Offer at once
		return a.hasten == key || inRealm > after && a.due(key, interval)
	}
	if o := a.realm.Abide; o != nil && o.Holds(env) && ready(offerAbide, o.After, o.Interval()) {
		return ask(offerAbide, "", t.AbideTitle, cmp(t.AbideAsk, a.realm.AbideText), o.Label)
	}
	if a.reigning() {
		if o := a.role.Ranks[a.rank].Abide; o != nil && o.Holds(env) && ready(offerAbide, o.After, o.Interval()) {
			return ask(offerAbide, "", t.AbideTitle, cmp(t.AbideAsk, a.role.Reign.AbideText), o.Label)
		}
	}

	// Moves: the way back from an errand, the rank's errands (only from the Role's Realm), the Realm's Offers.
	if a.errand && a.realm.ID != a.role.Realm && a.due(offerReturn, content.DefaultOfferEvery) {
		home := a.c.Afterlife.Realm(a.role.Realm)
		return ask(offerReturn, home.ID, home.Name, fmt.Sprintf(t.ReturnText, home.Name), t.ReturnLabel)
	}
	if a.role != nil && !a.errand {
		for i := range a.role.Ranks[a.rank].Offers {
			m := &a.role.Ranks[a.rank].Offers[i]
			if a.realm.ID == a.role.Realm && m.Holds(env) && ready(offerErrand+m.To, m.After, m.Interval()) {
				return ask(offerErrand+m.To, m.To, a.c.Afterlife.Realm(m.To).Name, m.Text, m.Label)
			}
		}
	}
	for i := range a.realm.Moves {
		m := &a.realm.Moves[i]
		if m.Kind == content.MoveOffer && m.Holds(env) && ready(offerMove+m.To, m.After, m.Interval()) {
			return ask(offerMove+m.To, m.To, a.c.Afterlife.Realm(m.To).Name, m.Text, m.Label)
		}
	}

	// Rebirth.
	rb := &a.realm.Rebirth
	if (a.year < rb.Start() && a.hasten != offerRebirth) || !rb.Holds(env) || !a.due(offerRebirth, rb.Interval()) {
		return false
	}
	if a.refusals >= rb.Limit() && !a.reigning() {
		a.expelled, a.status = true, Dead
		y.Entries = append(y.Entries, Entry{EventID: "rebirth_forced", Kind: KindSystem, Tone: content.ToneHard, Text: t.RebirthForced})
		a.seal(y)
		return true
	}
	text := t.RebirthText
	switch {
	case a.reigning() || a.refusals == 0:
	case a.refusals == rb.Limit()-1 && t.RebirthFinal != "":
		text += " " + t.RebirthFinal // say plainly that this is the last (2026-11-30 playtest)
	default:
		text += " " + fmt.Sprintf(t.RebirthCount, a.refusals, rb.Limit())
	}
	asked := ask(offerRebirth, "", t.RebirthTitle, text, t.RebirthAccept)
	// "Stay" says when the next Offer comes, or that the End comes first (2026-11-30 playtest: a declined Offer
	// was never asked again before the End, unannounced).
	stay := &a.offer.decision.Choices[1]
	if a.MortalYear()+rb.Interval() >= a.c.World.To && t.RebirthLast != "" {
		stay.Detail = t.RebirthLast
	} else if t.RebirthWait != "" {
		stay.Detail = fmt.Sprintf(t.RebirthWait, rb.Interval())
	}
	return asked
}

// chooseOffer answers the pending Offer.
func (a *Afterlife) chooseOffer(id string) ([]Entry, error) {
	o := a.offer
	if id != OfferAccept && id != OfferDecline {
		return nil, fmt.Errorf("choice %q does not belong to %q", id, o.decision.EventID)
	}
	a.offer, a.cur = nil, nil
	a.status = Running
	label := o.decision.Choices[0].Label
	if id == OfferDecline {
		if o.key == offerRebirth {
			a.declineRebirth()
		}
		return []Entry{{EventID: o.decision.EventID, Title: o.decision.Title, Text: a.c.Afterlife.Texts.OfferDeclined}}, nil
	}
	e := Entry{EventID: o.decision.EventID, Title: o.decision.Title, Text: label}
	switch {
	case o.key == offerRebirth:
		a.status = AtGate
		return []Entry{e, {EventID: "gate", Text: a.cosmo.GateText}}, nil
	case o.key == offerAbide:
		a.status = Abiding
		title, text := a.realm.Name, a.realm.AbideText
		if a.realm.Abide == nil && a.reigning() {
			title, text = a.role.Name, a.role.Reign.AbideText
		}
		return []Entry{e, {EventID: "abide", Title: title, Text: text}}, nil
	case strings.HasPrefix(o.key, offerErrand):
		a.errand = true
	case o.key == offerReturn:
		a.errand = false
	}
	a.enter(o.to)
	return []Entry{e, {EventID: "arrival", Title: a.realm.Name, Text: a.realm.Text}}, nil
}

// declineRebirth counts a declined rebirth Offer (a reigning Soul's declines do not count: it chooses to keep its
// throne) and restarts its interval.
func (a *Afterlife) declineRebirth() {
	a.offerLast[offerRebirth] = a.year
	if !a.reigning() {
		a.refusals++
	}
}

// OfferState is what the Soul can see of its rebirth Offers: how many it declined and how many more it may.
type OfferState struct {
	Refusals int `json:"refusals"`
	Limit    int `json:"limit"`
}

// Offers returns the count of declined rebirth Offers against the Realm's limit.
func (a *Afterlife) Offers() OfferState {
	return OfferState{Refusals: a.refusals, Limit: a.realm.Rebirth.Limit()}
}
