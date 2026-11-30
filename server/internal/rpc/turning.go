package rpc

import (
	"context"
	"errors"
	"slices"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/obs"
	"cestlavie/server/internal/store"
)

// "What if" (roadmap proposal 2026-11-29, settled 2026-11-30): after a Life, the three answers that moved it most,
// and a new Soul replayed up to one of them and answered otherwise. The branch is an ordinary Soul (it counts
// against MaxRunningSouls) that remembers the Soul it came from; the original is left as it was. ADR 0024 makes the
// cut exact: each logged answer carries its card.

// turningPoints are the answered cards of the current Life with another choice to take, the three that moved it most
// (the summed size of their stat changes, and every further line they set off), in the order they happened.
func turningPoints(sl *engine.Soul) []engine.TakenChoice {
	var points []engine.TakenChoice
	weight := map[int]int{}
	for _, t := range sl.TakenChoices() {
		if t.Afterlife || t.Kind != "" || t.Card == "" || len(t.Others) == 0 {
			continue
		}
		w := 5 * max(0, len(t.Outcome)-1)
		for _, e := range t.Outcome {
			for _, f := range e.Effects {
				w += max(f.Delta, -f.Delta)
			}
			if e.MoneyChange != 0 {
				w += 5
			}
		}
		weight[t.Action] = w
		points = append(points, t)
	}
	slices.SortStableFunc(points, func(a, b engine.TakenChoice) int { return weight[b.Action] - weight[a.Action] })
	points = points[:min(3, len(points))]
	slices.SortFunc(points, func(a, b engine.TakenChoice) int { return a.Action - b.Action })
	return points
}

func (s *Service) GetTurningPoints(ctx context.Context, msg *connect.Request[pb.GetTurningPointsRequest]) (*connect.Response[pb.GetTurningPointsResponse], error) {
	_, sl, err := s.load(ctx, msg.Msg.LifeId)
	if err != nil {
		return nil, err
	}
	out := &pb.GetTurningPointsResponse{}
	for _, t := range turningPoints(sl) {
		p := &pb.TurningPoint{Action: int32(t.Action), Age: int32(t.Age), Title: t.Title, Label: t.Label}
		for _, c := range t.Others {
			p.Others = append(p.Others, &pb.ChoiceOption{Id: c.ID, Label: c.Label, Risk: c.Risk})
		}
		out.Points = append(out.Points, p)
	}
	return connect.NewResponse(out), nil
}

func (s *Service) BranchSoul(ctx context.Context, msg *connect.Request[pb.BranchSoulRequest]) (*connect.Response[pb.StartLifeResponse], error) {
	req := msg.Msg
	row, sl, err := s.load(ctx, req.LifeId)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(sl.TakenChoices(), func(t engine.TakenChoice) bool { return t.Action == int(req.Action) && !t.Afterlife })
	if i < 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("no answer of this Life at that place in the log"))
	}
	point := sl.TakenChoices()[i]
	if !slices.ContainsFunc(point.Others, func(c engine.ChoiceOption) bool { return c.ID == req.ChoiceId }) {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("that is not another choice of the card"))
	}
	log := append(slices.Clone(row.Choices[:point.Action]), req.ChoiceId+"@"+point.Card)
	birth := engine.Birth{Year: int(row.BirthYear), Territory: row.Territory, Name: row.FirstLifeName}
	branch, err := engine.ReplaySoul(s.c, uint64(row.Seed), birth, log)
	if err != nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	}
	var res *connect.Response[pb.StartLifeResponse]
	err = s.inTx(ctx, func(q *store.Queries) error {
		if err := s.lockAccount(ctx, q); err != nil {
			return err
		}
		if err := roomForSoul(ctx, q); err != nil {
			return err
		}
		account := accountOf(ctx)
		created, err := q.CreateLife(ctx, store.CreateLifeParams{
			SoulID: account.id, Oauth: account.oauth, Seed: row.Seed, BirthYear: row.BirthYear, Territory: row.Territory,
			ContentVersion: s.version, FirstLifeName: row.FirstLifeName, Choices: log,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return connect.NewError(connect.CodeUnauthenticated, errors.New("inactive account"))
		}
		if err != nil {
			return connect.NewError(connect.CodeInternal, err)
		}
		if err := q.SetBranchOf(ctx, store.SetBranchOfParams{ID: created.ID, BranchOf: row.ID}); err != nil {
			return connect.NewError(connect.CodeInternal, err)
		}
		if err := q.SaveProgress(ctx, store.SaveProgressParams{
			ID: created.ID, Status: created.Status, Snapshot: snapshot(branch), ActionCount: int32(len(log)),
		}); err != nil {
			return connect.NewError(connect.CodeInternal, err)
		}
		created.BranchOf = pgtype.UUID{Bytes: row.ID, Valid: true}
		res = connect.NewResponse(&pb.StartLifeResponse{Life: view(created, branch)})
		return nil
	})
	if err != nil {
		return nil, err
	}
	obs.SoulsCreated.Inc()
	return res, nil
}
