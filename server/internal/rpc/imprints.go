package rpc

import (
	"context"
	"slices"

	"connectrpc.com/connect"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
)

// imprintEffects lists what an Imprint does, for the client to word with its own names (ADR 0022).
func imprintEffects(im *content.Imprint) []*pb.ImprintEffect {
	var out []*pb.ImprintEffect
	add := func(kind, key string, value int) {
		out = append(out, &pb.ImprintEffect{Kind: kind, Key: key, Value: int32(value)})
	}
	for _, s := range content.Stats {
		if d := im.Start.Stats[s]; d != 0 {
			add("start_stat", s, d)
		}
	}
	if im.Start.Money != 0 {
		add("money", "", int(im.Start.Money*10))
	}
	for _, s := range content.Skills {
		if d := im.Skills[s]; d != 0 {
			add("start_skill", s, d)
		}
	}
	for _, s := range content.Skills {
		if d := im.SkillGrowth[s]; d != 0 {
			add("skill_growth", s, d)
		}
	}
	if im.Heat != 0 {
		add("heat", "", im.Heat)
	}
	if im.Mortality != 0 {
		add("mortality", "", im.Mortality)
	}
	if im.Temperament != "" {
		add("temperament", im.Temperament, 0)
	}
	for _, g := range im.Gifts {
		add("gift", g, 0)
	}
	if im.WipeMemory {
		add("wipe_memory", "", 0)
	}
	return out
}

// GetImprintBook lists every Imprint of the content: in full the ones the account's Souls have received, by their
// hint the others (ADR 0022).
func (s *Service) GetImprintBook(ctx context.Context, _ *connect.Request[pb.GetImprintBookRequest]) (*connect.Response[pb.GetImprintBookResponse], error) {
	met, err := s.q.ListAccountImprints(ctx, soulID(ctx))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := &pb.GetImprintBookResponse{}
	for _, im := range s.c.Afterlife.Imprints {
		e := &pb.ImprintBookEntry{Id: im.ID, Name: im.Name, Kind: im.Kind, Lives: int32(im.Lives), Hint: im.Hint,
			Met: slices.Contains(met, im.ID), Pickable: im.CanPick()}
		if e.Met {
			e.Text, e.Effects = im.Text, imprintEffects(im)
		}
		out.Imprints = append(out.Imprints, e)
	}
	return connect.NewResponse(out), nil
}
