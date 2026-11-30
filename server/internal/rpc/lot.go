package rpc

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/store"
)

// The daily Fate Lot (roadmap proposal 2026-11-29, settled 2026-11-30): every UTC day has one seed, the same for every
// player, and the engine draws the birth year and Territory from it as it does for a random start. The day comes from
// the server clock here, in the RPC layer; the engine only ever sees the seed, so replay stays exact. A Soul started
// from the lot keeps its day (lives.lot_day) for its epitaph.

// lotDay is the UTC day of the lot in force; a variable so tests can fix it.
var lotDay = func() string { return time.Now().UTC().Format(time.DateOnly) }

// lotSeed is the seed of a day's lot: 63 bits of a hash of the day and a try number, non-negative like every stored
// seed. The lot is the first try whose Life lives past its first year: a lot everyone dies of at birth would end every
// player's day at once. Deterministic: the same day always gives the same seed on the same content.
func (s *Service) lotSeed(day string) int64 {
	var seed int64
	for try := range 32 {
		h := fnv.New64a()
		h.Write([]byte(fmt.Sprintf("cestlavie/lot/%s/%d", day, try)))
		seed = int64(h.Sum64() >> 1)
		sl, err := engine.StartSoul(s.c, uint64(seed), engine.Birth{})
		if err != nil {
			continue
		}
		l := sl.Life()
		l.Advance()
		if l.Status() == engine.Running || l.Age() >= 1 {
			return seed
		}
	}
	return seed
}

func (s *Service) GetDailyLot(_ context.Context, _ *connect.Request[pb.GetDailyLotRequest]) (*connect.Response[pb.GetDailyLotResponse], error) {
	day := lotDay()
	sl, err := engine.StartSoul(s.c, uint64(s.lotSeed(day)), engine.Birth{})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	o := sl.Life().Origin()
	return connect.NewResponse(&pb.GetDailyLotResponse{Day: day, BirthYear: int32(o.Year),
		TerritoryName: sl.Life().Territory().NameAt(o.Year)}), nil
}

// startLot starts a Soul from today's lot and records the day on it.
func (s *Service) startLot(ctx context.Context, req *pb.StartLifeRequest, kin []engine.Kin) (*connect.Response[pb.StartLifeResponse], error) {
	if req.BirthYear != 0 || req.Territory != "" || req.Country != "" || req.Imprint != "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("the daily lot fixes the birth: no year, place or Imprint"))
	}
	day := lotDay()
	res, err := s.startLife(ctx, s.lotSeed(day), engine.Birth{Name: req.Name}, req.Gentle, "", kin...)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(res.Msg.Life.LifeId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if err := s.q.SetLotDay(ctx, store.SetLotDayParams{ID: id, LotDay: day}); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	res.Msg.Life.LotDay = day
	return res, nil
}
