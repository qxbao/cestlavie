package rpc

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"connectrpc.com/connect"

	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/store"
)

// The Cohort Chronicle (roadmap proposal 2026-11-29, settled 2026-11-30, the compact version): anonymous figures of the
// finished Lives of other players born in the same Territory and decade — how many, how old they died, where their
// Judgments sent them. Nothing names a player or a Soul; a cohort of fewer than cohortMin Lives shows nothing; an
// account can keep its own Souls out (souls.cohort_private).

const cohortMin = 5

func (s *Service) GetCohort(ctx context.Context, msg *connect.Request[pb.GetCohortRequest]) (*connect.Response[pb.GetCohortResponse], error) {
	req := msg.Msg
	decade := int(req.BirthYear) / 10 * 10
	rows, err := s.q.CohortChronicles(ctx, soulID(ctx))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	var ages []int
	realms := map[string]int32{}
	for _, raw := range rows {
		var recs []engine.LifeRecord
		if json.Unmarshal(raw, &recs) != nil {
			continue
		}
		for _, r := range recs {
			if r.Territory != req.Territory || r.BirthYear/10*10 != decade {
				continue
			}
			ages = append(ages, r.Age)
			if r.Realm != "" {
				realms[r.Realm]++
			}
		}
	}
	out := &pb.GetCohortResponse{Decade: int32(decade)}
	if len(ages) < cohortMin {
		return connect.NewResponse(out), nil
	}
	slices.Sort(ages)
	out.Lives, out.MedianAge = int32(len(ages)), int32(ages[len(ages)/2])
	for id, n := range realms {
		if r := s.c.Afterlife.Realm(id); r != nil {
			out.Realms = append(out.Realms, &pb.CycleCount{Id: id, Name: r.Name, Count: n})
		}
	}
	slices.SortFunc(out.Realms, func(a, b *pb.CycleCount) int {
		if a.Count != b.Count {
			return int(b.Count - a.Count)
		}
		return strings.Compare(a.Id, b.Id)
	})
	out.Realms = out.Realms[:min(3, len(out.Realms))]
	return connect.NewResponse(out), nil
}

func (s *Service) GetCohortPrivacy(ctx context.Context, _ *connect.Request[pb.GetCohortPrivacyRequest]) (*connect.Response[pb.CohortPrivacy], error) {
	private, err := s.q.GetCohortPrivate(ctx, soulID(ctx))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&pb.CohortPrivacy{Private: private}), nil
}

func (s *Service) SetCohortPrivacy(ctx context.Context, msg *connect.Request[pb.CohortPrivacy]) (*connect.Response[pb.CohortPrivacy], error) {
	if err := s.q.SetCohortPrivate(ctx, store.SetCohortPrivateParams{ID: soulID(ctx), Private: msg.Msg.Private}); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&pb.CohortPrivacy{Private: msg.Msg.Private}), nil
}
