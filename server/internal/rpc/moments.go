package rpc

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"connectrpc.com/connect"

	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/store"
)

// maxKeptMoments is how many ledger lines a player may star in one Life; maxMomentText caps one line.
const (
	maxKeptMoments = 12
	maxMomentText  = 400
)

// keptMoment is a starred ledger line as stored in lives.moments (outside the action log, so replay never sees it).
type keptMoment struct {
	LifeNo    int    `json:"life_no"`
	Year      int    `json:"year"`
	Age       int    `json:"age"`
	Afterlife bool   `json:"afterlife,omitempty"`
	Text      string `json:"text"`
}

func keptMoments(raw json.RawMessage) []keptMoment {
	var out []keptMoment
	_ = json.Unmarshal(raw, &out)
	return out
}

func keptMomentsPB(raw json.RawMessage) []*pb.KeptMoment {
	var out []*pb.KeptMoment
	for _, m := range keptMoments(raw) {
		out = append(out, &pb.KeptMoment{LifeNo: int32(m.LifeNo), Year: int32(m.Year), Age: int32(m.Age), Afterlife: m.Afterlife, Text: m.Text})
	}
	return out
}

func focusYearsPB(shares []engine.FocusShare) []*pb.FocusShare {
	var out []*pb.FocusShare
	for _, f := range shares {
		out = append(out, &pb.FocusShare{Id: f.ID, Name: f.Name, Years: int32(f.Years)})
	}
	return out
}

// StarMoment stars a ledger line, or removes the star when the same line is sent again. The list lives beside
// the Soul and never enters the action log, so a replay (and the RNG) is untouched.
func (s *Service) StarMoment(ctx context.Context, msg *connect.Request[pb.StarMomentRequest]) (*connect.Response[pb.StarMomentResponse], error) {
	m := msg.Msg.Moment
	if m == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid Moment"))
	}
	text := strings.TrimSpace(m.Text)
	if text == "" || len(text) > maxMomentText || m.LifeNo < 1 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid Moment"))
	}
	row, err := s.ownedRow(ctx, msg.Msg.LifeId)
	if err != nil {
		return nil, err
	}
	kept := keptMoments(row.Moments)
	same := func(k keptMoment) bool {
		return k.LifeNo == int(m.LifeNo) && k.Year == int(m.Year) && k.Afterlife == m.Afterlife && k.Text == text
	}
	if i := slices.IndexFunc(kept, same); i >= 0 {
		kept = slices.Delete(kept, i, i+1)
	} else {
		inLife := 0
		for _, k := range kept {
			if k.LifeNo == int(m.LifeNo) {
				inLife++
			}
		}
		if inLife >= maxKeptMoments {
			return nil, connect.NewError(connect.CodeResourceExhausted, errors.New("too many Moments in this Life"))
		}
		kept = append(kept, keptMoment{LifeNo: int(m.LifeNo), Year: int(m.Year), Age: int(m.Age), Afterlife: m.Afterlife, Text: text})
	}
	raw, err := json.Marshal(kept)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if err := s.q.SetMoments(ctx, store.SetMomentsParams{ID: row.ID, SoulID: row.SoulID, Moments: raw}); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&pb.StarMomentResponse{KeptMoments: keptMomentsPB(raw)}), nil
}
