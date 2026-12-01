package rpc

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"time"

	"connectrpc.com/connect"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/obs"
	"cestlavie/server/internal/store"
)

// The statuses a Soul row can end in (besides running).
const statusAbided = "abided"

// kinOf is what the Soul being played knows of the player's other Souls: where each lineage lives. Only
// Souls of the same account count (no multiplayer); the engine gets it as a recorded action, never by itself.
func (s *Service) kinOf(ctx context.Context, self store.Life) ([]engine.Kin, error) {
	rows, err := s.q.ListRunningKin(ctx, soulID(ctx))
	if err != nil {
		return nil, err
	}
	var kin []engine.Kin
	for _, r := range rows {
		if r.ID == self.ID {
			continue
		}
		var k engine.Kin
		_ = json.Unmarshal(r.Lineage, &k)
		if k.Territory == "" { // no lineage yet: the Soul is still a familiar one, from where it was born
			k = engine.Kin{Territory: r.Territory, Year: int(r.BirthYear)}
		}
		k.Soul = r.ID.String()
		kin = append(kin, k)
	}
	return kin, nil
}

// prepareKinForAdvance keeps the inputs for this batch stable if it is replayed.
func (s *Service) prepareKinForAdvance(ctx context.Context, row store.Life, sl *engine.Soul) ([]string, error) {
	kin := sl.Kin()
	if len(kin) == 0 || (sl.Stage() != engine.StageLife && sl.Stage() != engine.StageAfterlife && sl.Stage() != engine.StageGate) {
		return nil, nil
	}
	open, err := s.kinOf(ctx, row)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	ids := make(map[string]bool, len(open))
	for _, k := range open {
		ids[k.Soul] = true
	}
	active := kin[:0]
	for _, k := range kin {
		if ids[k.Soul] {
			active = append(active, k)
		}
	}
	sl.UpdateKin(active)
	return []string{engine.KinUpdateAction(active)}, nil
}

// closeIfEnded files a Soul that Dissolved or Abided into the Chronicle: its status and the record of every
// Life are written once, and the Soul accepts no more actions.
func (s *Service) closeIfEnded(ctx context.Context, row *store.Life, sl *engine.Soul) error {
	if !sl.Closed() || row.Status != statusRunning {
		return nil
	}
	status := statusDissolved
	if sl.Stage() == engine.StageAbiding {
		status = statusAbided
	}
	rec, _ := json.Marshal(sl.Chronicle())
	if err := s.q.CloseSoul(ctx, store.CloseSoulParams{ID: row.ID, Status: status, Chronicle: rec, Snapshot: snapshot(sl)}); err != nil {
		return err
	}
	row.Status = status
	obs.LivesFinished.Inc(status)
	return nil
}

func (s *Service) ListSouls(ctx context.Context, _ *connect.Request[pb.ListSoulsRequest]) (*connect.Response[pb.ListSoulsResponse], error) {
	rows, err := s.q.ListSouls(ctx, soulID(ctx))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := &pb.ListSoulsResponse{MaxRunning: MaxRunningSouls}
	for _, r := range rows {
		// A Soul saved on older content moves to the current one when it still plays (ADR 0018); one that cannot
		// stays outdated and is offered a restart.
		if moved, err := s.migrate(ctx, r); err == nil {
			r = moved
		}
		var snap struct {
			Stage         string `json:"stage"`
			Lives         int32  `json:"lives"`
			Name          string `json:"name"`
			BirthYear     int32  `json:"birth_year"`
			TerritoryName string `json:"territory_name"`
		}
		_ = json.Unmarshal(r.Snapshot, &snap)
		sum := &pb.SoulSummary{
			LifeId: r.ID.String(), Status: r.Status, Stage: snap.Stage, LivesLived: max(snap.Lives, 1),
			BirthYear: r.BirthYear, UpdatedAt: r.UpdatedAt.Time.Format(time.RFC3339),
			Outdated: r.Status == statusRunning && r.ContentVersion != s.version, Branch: r.BranchOf.Valid,
			// The character the Soul is living now (or lived last); older rows saved before the name fall back to the
			// first Life's chosen name.
			Name: cmp.Or(snap.Name, r.FirstLifeName),
		}
		if sum.Name == "" { // saved before the name was kept: redraw the first Life's birth, which needs no choices
			sum.Name = s.birthName(r)
		}
		if t := s.c.World.Territory(r.Territory); t != nil {
			sum.TerritoryName = t.NameAt(int(r.BirthYear))
		}
		if snap.BirthYear > 0 && snap.TerritoryName != "" { // the Life the Soul lives now (or lived last)
			sum.BirthYear, sum.TerritoryName = snap.BirthYear, snap.TerritoryName
		}
		out.Souls = append(out.Souls, sum)
	}
	return connect.NewResponse(out), nil
}

// birthName is the name the first Life of a Soul was born with, drawn again from its seed, year and place on the
// current content. It stands in for a name the Soul's save did not keep; for an outdated Soul it can differ if
// the name lists or naming rules changed since.
func (s *Service) birthName(r store.Life) string {
	sl, err := engine.StartSoul(s.c, uint64(r.Seed), engine.Birth{Year: int(r.BirthYear), Territory: r.Territory, Name: r.FirstLifeName})
	if err != nil {
		return ""
	}
	return sl.Life().Identity().Name
}

func (s *Service) GetChronicle(ctx context.Context, _ *connect.Request[pb.GetChronicleRequest]) (*connect.Response[pb.GetChronicleResponse], error) {
	rows, err := s.q.ListSouls(ctx, soulID(ctx))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := &pb.GetChronicleResponse{}
	for _, r := range rows {
		if r.Status == statusRunning {
			continue
		}
		var recs []engine.LifeRecord
		if err := json.Unmarshal(r.Chronicle, &recs); err != nil {
			return nil, connect.NewError(connect.CodeInternal, errors.New("unreadable Chronicle record"))
		}
		cs := &pb.ChronicleSoul{LifeId: r.ID.String(), Status: r.Status, KeptMoments: keptMomentsPB(r.Moments)}
		if r.ClosedAt.Valid {
			cs.ClosedAt = r.ClosedAt.Time.Format(time.RFC3339)
		}
		for _, rec := range recs {
			cs.Lives = append(cs.Lives, s.chronicleLife(rec))
			cs.Kalpa = int32(max(int(cs.Kalpa), rec.Kalpa))
		}
		cs.Marks = soulMarks(recs)
		out.Souls = append(out.Souls, cs)
	}
	return connect.NewResponse(out), nil
}

// chronicleLife puts the display names (Territory, Realms, Role) on the ids a record keeps.
func (s *Service) chronicleLife(rec engine.LifeRecord) *pb.ChronicleLife {
	l := &pb.ChronicleLife{
		No: int32(rec.No), BirthYear: int32(rec.BirthYear), Territory: rec.Territory, Faith: rec.Faith, Age: int32(rec.Age), Ending: rec.Ending,
		Kalpa:    int32(max(rec.Kalpa, 1)),
		Identity: identityPB(rec.Identity),
		Legacy: &pb.Legacy{
			Wealth: int32(rec.Legacy.Wealth), Power: int32(rec.Legacy.Power), Longevity: int32(rec.Legacy.Longevity),
			Happiness: int32(rec.Legacy.Happiness), Lineage: int32(rec.Legacy.Lineage), HistoricalMark: int32(rec.Legacy.HistoricalMark),
		},
	}
	if t := s.c.World.Territory(rec.Territory); t != nil {
		l.TerritoryName = t.NameAt(rec.BirthYear)
	}
	if r := s.c.Afterlife.Realm(rec.Realm); r != nil {
		l.RealmName = r.Name
		if rec.Faith == "none" {
			// Older Chronicles kept the Life's affiliation. Its stored first Realm reflects the
			// Judgment actually played, including the previous defaults for Christian and Hindu births.
			switch {
			case r.Cosmology == "christianity":
				l.Faith = "christian"
			case rec.Territory == "india":
				l.Faith = "hindu"
			default:
				l.Faith = "folk"
			}
		}
	}
	l.Scenarios = scenarioNames(s.c, rec.Scenarios)
	for _, sh := range rec.Shifts {
		sc, t := s.c.Scenario(sh.Scenario), s.c.World.Territory(sh.Territory)
		if sc == nil || t == nil { // dropped from the content since
			continue
		}
		l.Shifts = append(l.Shifts, &pb.WorldShiftView{ScenarioName: sc.Name, TerritoryName: t.NameAt(sh.Year),
			Year: int32(sh.Year), Kind: engine.ShiftKind(sc, sh)})
	}
	for _, d := range rec.AfterlifeDeeds {
		l.AfterlifeDeeds = append(l.AfterlifeDeeds, deedPB(d))
	}
	l.RealmNames = []string{}
	for _, id := range rec.Realms {
		if r := s.c.Afterlife.Realm(id); r != nil {
			l.RealmNames = append(l.RealmNames, r.Name)
		}
	}
	if role := s.c.Afterlife.Role(rec.Role); role != nil {
		l.RoleName = role.Name
		for _, k := range role.Ranks {
			if k.ID == rec.Rank {
				l.RankName = k.Name
			}
		}
	}
	return l
}

// scenarioNames puts the display names on the scenario ids a record keeps (an id the content dropped is left out).
func scenarioNames(c *content.Bundle, ids []string) []string {
	names := []string{}
	for _, id := range ids {
		if sc := c.Scenario(id); sc != nil {
			names = append(names, sc.Name)
		}
	}
	return names
}
