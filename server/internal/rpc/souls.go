package rpc

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/store"
)

// MaxRunningSouls is how many playable Souls one account may hold. Closed Souls (Dissolution or Abiding) move to
// the Chronicle and do not count; an outdated Soul counts until it is restarted or deleted.
const MaxRunningSouls = 8

// errSoulLimit is returned by StartLife (and the replays that start a Soul) once the account holds the limit.
var errSoulLimit = connect.NewError(connect.CodeResourceExhausted, errors.New("soul_limit: the account already holds the most running Souls"))

// roomForSoul fails when the account already holds MaxRunningSouls running Souls.
func roomForSoul(ctx context.Context, q *store.Queries) error {
	n, err := q.CountRunningSouls(ctx, soulID(ctx))
	if err != nil {
		return connect.NewError(connect.CodeInternal, err)
	}
	if n >= MaxRunningSouls {
		return errSoulLimit
	}
	return nil
}

// DeleteSoul deletes one of the account's Souls for good, with its share links. It cannot be undone.
func (s *Service) DeleteSoul(ctx context.Context, msg *connect.Request[pb.DeleteSoulRequest]) (*connect.Response[pb.DeleteSoulResponse], error) {
	row, err := s.ownedRow(ctx, msg.Msg.LifeId)
	if err != nil {
		return nil, err
	}
	if err := s.inTx(ctx, func(q *store.Queries) error { return deleteSoul(ctx, q, row) }); err != nil {
		return nil, err
	}
	s.souls.drop(row.ID)
	return connect.NewResponse(&pb.DeleteSoulResponse{}), nil
}

// deleteSoul removes the share links, then the Soul; the caller runs it in a transaction.
func deleteSoul(ctx context.Context, q *store.Queries, row store.Life) error {
	if err := q.DeleteLifeShares(ctx, row.ID); err != nil {
		return connect.NewError(connect.CodeInternal, err)
	}
	n, err := q.DeleteLife(ctx, store.DeleteLifeParams{ID: row.ID, SoulID: soulID(ctx)})
	if err != nil {
		return connect.NewError(connect.CodeInternal, err)
	}
	if n == 0 {
		return connect.NewError(connect.CodeNotFound, errors.New("no such Life"))
	}
	return nil
}

// RestartSoul replaces an outdated Soul by a new one born from the same seed, year and place on the current content.
// A Soul that is not outdated is refused: it can still be played. A closed Soul (Dissolution or Abiding) is refused
// too: it belongs to the Chronicle, and replacing it would delete that record.
func (s *Service) RestartSoul(ctx context.Context, msg *connect.Request[pb.RestartSoulRequest]) (*connect.Response[pb.StartLifeResponse], error) {
	row, err := s.ownedRow(ctx, msg.Msg.LifeId)
	if err != nil {
		return nil, err
	}
	if row.Status != statusRunning {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("the Soul is closed"))
	}
	if row.ContentVersion == s.version {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("the Soul is not outdated"))
	}
	// A restart swaps one Soul for another, so it never grows the account: no limit check (an account over the
	// limit, e.g. after a merge, can still restart its outdated Souls).
	kin, err := s.kinOf(ctx, row)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	// The new Soul and the removal of the old one commit together: a failure leaves the account as it was.
	var res *connect.Response[pb.StartLifeResponse]
	err = s.inTx(ctx, func(q *store.Queries) error {
		var err error
		if res, err = s.startLifeChecked(ctx, q, row.Seed, engine.Birth{Year: int(row.BirthYear), Territory: row.Territory, Name: row.FirstLifeName}, false, "", kin...); err != nil {
			return err
		}
		return deleteSoul(ctx, q, row)
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}
