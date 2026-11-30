package rpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"sync"

	"connectrpc.com/connect"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/store"
	"cestlavie/server/internal/store/sqlcgen"
)

// worldChangedKey marks a snapshot written by a migration that changed the Soul's world (ADR 0018); GetLife reports it
// once, and the next save writes a snapshot without it.
const worldChangedKey = "world_changed_year"

// errUnreproducible is the refusal for a Soul whose birth no longer plays on the current content.
var errUnreproducible = errors.New("the Life was created with a different content version and cannot be reproduced")

// unreproducible remembers the Souls whose birth failed to replay on this content version, keyed by row and log
// length, so the list of Souls does not replay them again on every visit.
var unreproducible sync.Map

// failedActionRe reads the index of the action a replay stopped at (engine: "replay action #%d: …").
var failedActionRe = regexp.MustCompile(`replay action #(\d+)`)

// migrate moves a running Soul saved on older content to the current content (ADR 0018). Its choice log is replayed on
// the current content: when the whole log plays and lands on the saved snapshot, only wording changed and the Soul
// moves silently. Otherwise the Soul keeps the longest start of its log that still plays and is marked with the year
// its world changed. The replay error names the action it stopped at, and everything before it played, so that start
// is tried first; a binary search (every shorter start of a playable log plays too) is the fallback. A Soul whose
// birth itself no longer plays stays outdated (RestartSoul).
func (s *Service) migrate(ctx context.Context, row store.Life) (store.Life, error) {
	if row.Status != statusRunning {
		return row, nil
	}
	if row.ContentVersion == s.version {
		return s.annotate(ctx, row), nil
	}
	memo := fmt.Sprintf("%s/%s/%s/%d", row.ID, row.ContentVersion, s.version, len(row.Choices))
	if _, ok := unreproducible.Load(memo); ok {
		return row, connect.NewError(connect.CodeFailedPrecondition, errUnreproducible)
	}
	replay := func(n int) (sl *engine.Soul, err error) {
		defer func() { // a log that trips the engine on changed content counts as one that does not play
			if p := recover(); p != nil {
				sl, err = nil, fmt.Errorf("replay panicked: %v", p)
			}
		}()
		return engine.ReplaySoul(s.c, uint64(row.Seed), engine.Birth{
			Year: int(row.BirthYear), Territory: row.Territory, Name: row.FirstLifeName,
		}, row.Choices[:n])
	}
	keep := len(row.Choices)
	sl, err := replay(keep)
	changed := err != nil
	if err != nil {
		if m := failedActionRe.FindStringSubmatch(err.Error()); m != nil {
			if at, _ := strconv.Atoi(m[1]); at < keep {
				if sl, err = replay(at); err == nil {
					keep = at
				}
			}
		}
	}
	if err != nil {
		lo, hi := 0, keep-1 // the longest playable start lies in [lo, hi]; lo = -1 means none
		if _, err := replay(0); err != nil {
			unreproducible.Store(memo, true)
			return row, connect.NewError(connect.CodeFailedPrecondition, errUnreproducible)
		}
		for lo < hi {
			mid := (lo + hi + 1) / 2
			if _, err := replay(mid); err == nil {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		keep = lo
		if sl, err = replay(keep); err != nil {
			return row, connect.NewError(connect.CodeInternal, err)
		}
	}
	if !changed {
		// The snapshot was saved after the last Advance, which plays on past the last choice: catch up to it.
		var saved struct {
			Year  int          `json:"year"`
			Stage engine.Stage `json:"stage"`
		}
		_ = json.Unmarshal(row.Snapshot, &saved)
		for range 3 {
			if sl.Stage() != saved.Stage || sl.Life().Year() >= saved.Year || len(sl.Advance()) == 0 {
				break
			}
		}
	}
	snap := snapshot(sl)
	if !changed && !sameSnapshot(row.Snapshot, snap) {
		changed = true
	}
	if changed {
		var m map[string]any
		_ = json.Unmarshal(snap, &m)
		m[worldChangedKey] = sl.Life().Year()
		snap, _ = json.Marshal(m)
	}
	n, err := s.q.MigrateLife(ctx, sqlcgen.MigrateLifeParams{
		ID: row.ID, OldVersion: row.ContentVersion, ContentVersion: s.version, Choices: row.Choices[:keep], Snapshot: snap,
	})
	if err != nil {
		return row, connect.NewError(connect.CodeInternal, err)
	}
	if n == 0 { // another request moved it first: read what it wrote
		return s.ownedRow(ctx, row.ID.String())
	}
	row.ContentVersion, row.Choices, row.Snapshot = s.version, row.Choices[:keep], snap
	return row, nil
}

// sameSnapshot compares two saved snapshots as JSON values (the database may reorder keys).
func sameSnapshot(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}

// worldChangedYear reads the mark a changing migration left in the snapshot (0 when there is none).
func worldChangedYear(snapshot []byte) int32 {
	var m map[string]json.RawMessage
	if json.Unmarshal(snapshot, &m) != nil {
		return 0
	}
	var year int32
	_ = json.Unmarshal(m[worldChangedKey], &year)
	return year
}

// unannotatable remembers the logs whose card annotation failed, so a Soul is not replayed for it on every request.
var unannotatable sync.Map

// annotate writes the card of every answer into a log saved before ADR 0024, while the Soul is still on the content
// it was played on, so the next content change can cut it at the first changed card. It changes nothing the player
// sees; on any failure the log stays as it was.
func (s *Service) annotate(ctx context.Context, row store.Life) store.Life {
	if !engine.LogNeedsCards(row.Choices) {
		return row
	}
	memo := fmt.Sprintf("%s/%s/%d", row.ID, row.ContentVersion, len(row.Choices))
	if _, ok := unannotatable.Load(memo); ok {
		return row
	}
	log, err := func() (log []string, err error) {
		defer func() {
			if p := recover(); p != nil {
				log, err = nil, fmt.Errorf("annotation panicked: %v", p)
			}
		}()
		return engine.AnnotateLog(s.c, uint64(row.Seed), engine.Birth{
			Year: int(row.BirthYear), Territory: row.Territory, Name: row.FirstLifeName,
		}, row.Choices)
	}()
	if err != nil {
		unannotatable.Store(memo, true)
		return row
	}
	n, err := s.q.AnnotateChoices(ctx, sqlcgen.AnnotateChoicesParams{
		ID: row.ID, ContentVersion: row.ContentVersion, ActionCount: int32(len(row.Choices)), Choices: log,
	})
	if err == nil && n == 1 {
		row.Choices = log
	}
	return row
}
