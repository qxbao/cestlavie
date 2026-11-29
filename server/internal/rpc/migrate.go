package rpc

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"

	"connectrpc.com/connect"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/store"
	"cestlavie/server/internal/store/sqlcgen"
)

// worldChangedKey marks a snapshot written by a migration that changed the Soul's world (ADR 0018); GetLife reports it
// once, and the next save writes a snapshot without it.
const worldChangedKey = "world_changed_year"

// migrate moves a running Soul saved on older content to the current content (ADR 0018). Its choice log is replayed on
// the current content: when the whole log plays and lands on the saved snapshot, only wording changed and the Soul
// moves silently. Otherwise the Soul keeps the longest start of its log that still plays (every shorter start of a
// playable log plays too, so a binary search finds it) and is marked with the year its world changed. A Soul whose
// birth itself no longer plays stays outdated (RestartSoul).
func (s *Service) migrate(ctx context.Context, row store.Life) (store.Life, error) {
	if row.ContentVersion == s.c.Version || row.Status != statusRunning {
		return row, nil
	}
	replay := func(n int) (*engine.Soul, error) {
		return engine.ReplaySoul(s.c, uint64(row.Seed), engine.Birth{
			Year: int(row.BirthYear), Territory: row.Territory, Name: row.FirstLifeName,
		}, row.Choices[:n])
	}
	keep := len(row.Choices)
	sl, err := replay(keep)
	changed := err != nil
	if err != nil {
		lo, hi := 0, keep-1 // the longest playable start lies in [lo, hi]; lo = -1 means none
		if _, err := replay(0); err != nil {
			return row, connect.NewError(connect.CodeFailedPrecondition,
				errors.New("the Life was created with a different content version and cannot be reproduced"))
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
		ID: row.ID, OldVersion: row.ContentVersion, ContentVersion: s.c.Version, Choices: row.Choices[:keep], Snapshot: snap,
	})
	if err != nil {
		return row, connect.NewError(connect.CodeInternal, err)
	}
	if n == 0 { // another request moved it first: read what it wrote
		return s.ownedRow(ctx, row.ID.String())
	}
	row.ContentVersion, row.Choices, row.Snapshot = s.c.Version, row.Choices[:keep], snap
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
