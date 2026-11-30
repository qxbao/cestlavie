package rpc

import (
	"context"
	"slices"
	"strings"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/store/sqlcgen"
)

// imprintEffects lists what an Imprint does, for the client to word with its own names (ADR 0022).
func imprintEffects(c *content.Bundle, im *content.Imprint) []*pb.ImprintEffect {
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
	keys := make([]string, 0, len(im.CardWeights))
	for k := range im.CardWeights {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		kind, v, _ := strings.Cut(k, ":")
		switch kind {
		case "pursuit": // the client reads the Pursuit's own name
			if p := c.Pursuit(v); p != nil {
				v = p.Name
			}
			add("card_weight_pursuit", v, im.CardWeights[k])
		case "scene":
			add("card_weight_scene", v, im.CardWeights[k])
		default:
			add("card_weight_anomaly", "", im.CardWeights[k])
		}
	}
	for _, o := range im.GateOptions {
		add("gate_option", o.Label, 0)
	}
	if im.Income != 0 {
		add("income", "", im.Income)
	}
	for _, st := range content.Stats {
		if d := im.Yearly[st]; d != 0 {
			add("yearly", st, d)
		}
	}
	return out
}

// recordBook remembers in the account's Imprint Book every Imprint the Soul holds or has earned and every Hidden
// line it opened, and returns a notice for each the account meets for the first time, in that order (ADR 0030).
func (s *Service) recordBook(ctx context.Context, account uuid.UUID, sl *engine.Soul) ([]*pb.ImprintNotice, error) {
	pending := sl.PendingImprints()
	var ids []string
	for _, h := range sl.Imprints() {
		ids = append(ids, h.ID)
	}
	ids = append(ids, pending...)
	ids = append(ids, sl.MetLines()...)
	if len(ids) == 0 {
		return nil, nil
	}
	fresh, err := s.q.RecordImprints(ctx, sqlcgen.RecordImprintsParams{AccountID: account, Imprints: ids})
	if err != nil || len(fresh) == 0 {
		return nil, err
	}
	c := sl.Content()
	var out []*pb.ImprintNotice
	for _, id := range ids {
		if !slices.Contains(fresh, id) || slices.ContainsFunc(out, func(n *pb.ImprintNotice) bool { return n.Id == id }) {
			continue
		}
		if im := c.Afterlife.Imprint(id); im != nil {
			out = append(out, &pb.ImprintNotice{Kind: "imprint", Id: id, Name: im.Name, Mood: im.Kind, Rarity: im.Rarity, Pending: slices.Contains(pending, id)})
			continue
		}
		for _, im := range c.Afterlife.Imprints {
			keys, names := im.LineKeys()
			if k := slices.Index(keys, id); k >= 0 {
				out = append(out, &pb.ImprintNotice{Kind: "line", Id: id, Name: names[k], ImprintName: im.Name})
			}
		}
	}
	return out, nil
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
		e := &pb.ImprintBookEntry{Id: im.ID, Name: im.Name, Kind: im.Kind, Rarity: im.Rarity, Lives: int32(im.Lives), Hint: im.Hint,
			Met: slices.Contains(met, im.ID), Pickable: im.CanPick()}
		if e.Met {
			e.Text, e.Effects = im.Text, imprintEffects(s.c, im)
			for _, l := range im.Lines { // Hidden lines: named once opened, a hint before (ADR 0030)
				e.Lines = append(e.Lines, hiddenLine(met, content.LineKey(im.ID, l.ID), l.Name, l.Hint, false))
			}
			for _, q := range im.Quests {
				e.Lines = append(e.Lines, hiddenLine(met, content.LineKey(im.ID, q.ID), q.Name, q.Hint, true))
			}
		}
		out.Imprints = append(out.Imprints, e)
	}
	return connect.NewResponse(out), nil
}

func hiddenLine(met []string, key, name, hint string, afterlife bool) *pb.HiddenLine {
	l := &pb.HiddenLine{Hint: hint, Opened: slices.Contains(met, key), Afterlife: afterlife}
	if l.Opened {
		l.Name = name
	}
	return l
}
