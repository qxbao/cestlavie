// Package devreview is the dev-only API behind the web client's content review page: it lists the cards
// of content/ and lets a human approve or flag them, writing the decision back into the YAML files.
//
// It must never serve production: cmd/server registers it only in builds with the `dev` tag, and the
// handler additionally refuses any request that does not come from the loopback interface.
package devreview

import (
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"strings"

	"cestlavie/server/content"
	"cestlavie/server/content/review"
)

// Prefix is the URL prefix of the dev API.
const Prefix = "/dev/review/"

// cardView is a card with the latest human verdict on it.
type cardView struct {
	review.Card
	Verdict string `json:"verdict,omitempty"` // ok | flag
	Note    string `json:"note,omitempty"`
}

type decision struct {
	Key    string `json:"key"`
	Action string `json:"action"` // approve | flag
	Note   string `json:"note"`
}

// Register mounts the API on mux; dir is the content directory.
func Register(mux *http.ServeMux, dir string) {
	mux.HandleFunc("GET "+Prefix+"cards", local(func(w http.ResponseWriter, _ *http.Request) {
		cards, err := list(dir)
		reply(w, cards, err)
	}))
	mux.HandleFunc("POST "+Prefix+"decision", local(func(w http.ResponseWriter, r *http.Request) {
		var d decision
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&d); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		c, err := decide(dir, d)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		reply(w, c, nil)
	}))
}

func list(dir string) ([]cardView, error) {
	cards, err := review.List(dir)
	if err != nil {
		return nil, err
	}
	human := map[string]review.Verdict{} // bucket+card → latest human verdict
	loaded := map[string]bool{}
	out := make([]cardView, 0, len(cards))
	for _, c := range cards {
		if !loaded[c.Bucket] {
			loaded[c.Bucket] = true
			vs, err := review.Verdicts(dir, c.Bucket)
			if err != nil {
				return nil, err
			}
			for _, v := range vs {
				if v.By == "human" {
					human[c.Bucket+"\x00"+v.Card] = v
				}
			}
		}
		v := human[c.Bucket+"\x00"+c.Key]
		out = append(out, cardView{Card: c, Verdict: v.Verdict, Note: v.Note})
	}
	return out, nil
}

// decide applies a human decision: approve marks the card reviewed, flag sends it back to draft with a
// note. Both are recorded in the bucket's review file.
func decide(dir string, d decision) (cardView, error) {
	c, err := review.Find(dir, d.Key)
	if err != nil {
		return cardView{}, err
	}
	v := review.Verdict{Card: c.Key, By: "human", Note: strings.TrimSpace(d.Note)}
	status := content.StatusDraft
	switch d.Action {
	case "approve":
		v.Verdict, status = "ok", content.StatusReviewed
	case "flag":
		v.Verdict = "flag"
	default:
		return cardView{}, errBadAction
	}
	if err := review.Record(dir, c.Bucket, v); err != nil { // validates the note before the card changes
		return cardView{}, err
	}
	if err := review.SetStatus(dir, c.Key, status); err != nil {
		return cardView{}, err
	}
	c.Status = status
	return cardView{Card: c, Verdict: v.Verdict, Note: v.Note}, nil
}

type apiError string

func (e apiError) Error() string { return string(e) }

const errBadAction = apiError("action must be approve or flag")

// local refuses requests that do not come from the loopback interface.
func local(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsLoopback() {
			http.Error(w, "dev API is local only", http.StatusForbidden)
			return
		}
		// Block cross-site requests from other pages open in the developer's browser: a write must be
		// JSON (which forces a CORS preflight) and any Origin must be a local one.
		if r.Method != http.MethodGet && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(w, "dev API writes must be application/json", http.StatusUnsupportedMediaType)
			return
		}
		if o := r.Header.Get("Origin"); o != "" {
			u, err := url.Parse(o)
			if ip := net.ParseIP(u.Hostname()); err != nil || (u.Hostname() != "localhost" && (ip == nil || !ip.IsLoopback())) {
				http.Error(w, "dev API rejects foreign origins", http.StatusForbidden)
				return
			}
		}
		h(w, r)
	}
}

func reply(w http.ResponseWriter, v any, err error) {
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
