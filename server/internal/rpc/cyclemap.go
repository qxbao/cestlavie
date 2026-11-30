package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"connectrpc.com/connect"

	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/store"
)

// The Cycle map (docs/game-design.md, "Cycle map"): where a Soul, or every Soul of an account, has been born,
// which Faiths it lived and which Realms it reached. It never touches the action log and never replays: a running
// Soul's visits ride in its snapshot (written with every save), a closed Soul's in its Chronicle.

// cycleVisit is what the map keeps of one Life.
type cycleVisit struct {
	Territory string   `json:"t"`
	Year      int      `json:"y"`
	Faith     string   `json:"f"`
	Realms    []string `json:"r,omitempty"`
}

func cycleVisits(recs []engine.LifeRecord) []cycleVisit {
	out := make([]cycleVisit, 0, len(recs))
	for _, r := range recs {
		out = append(out, cycleVisit{Territory: r.Territory, Year: r.BirthYear, Faith: r.Faith, Realms: r.Realms})
	}
	return out
}

// soulVisits are the Lives of a Soul so far: the Chronicle's records (made at each death) and the Life in
// progress, which has none yet.
func soulVisits(sl *engine.Soul) []cycleVisit {
	visits := cycleVisits(sl.Chronicle())
	if len(visits) < sl.Lives() {
		l := sl.Life()
		faith, _, _ := strings.Cut(l.Faith(), ":")
		visits = append(visits, cycleVisit{Territory: l.Origin().Territory, Year: l.Origin().Year, Faith: faith})
	}
	return visits
}

// cyclePeriods are the columns of the map: the brief periods of content/briefs (ADR 0007), the last one open.
var cyclePeriods = []struct {
	from, to int
	label    string
}{
	{1850, 1899, "1850–1899"}, {1900, 1944, "1900–1944"}, {1945, 1974, "1945–1974"},
	{1975, 1999, "1975–1999"}, {2000, 2024, "2000–2024"}, {2025, 1 << 30, "2025 về sau"},
}

func cyclePeriod(year int) int {
	for i, p := range cyclePeriods {
		if year <= p.to {
			return i
		}
	}
	return len(cyclePeriods) - 1
}

// rowVisits reads the visits of one saved Soul. A running Soul saved before the map existed has only its first
// birth, from the row itself, until its next save.
func rowVisits(r store.Life) []cycleVisit {
	if r.Status != statusRunning {
		var recs []engine.LifeRecord
		if json.Unmarshal(r.Chronicle, &recs) == nil && len(recs) > 0 {
			return cycleVisits(recs)
		}
	} else {
		var snap struct {
			Cycle []cycleVisit `json:"cycle"`
		}
		if json.Unmarshal(r.Snapshot, &snap) == nil && len(snap.Cycle) > 0 {
			return snap.Cycle
		}
	}
	return []cycleVisit{{Territory: r.Territory, Year: int(r.BirthYear)}}
}

func (s *Service) GetCycleMap(ctx context.Context, msg *connect.Request[pb.GetCycleMapRequest]) (*connect.Response[pb.GetCycleMapResponse], error) {
	var rows []store.Life
	if msg.Msg.LifeId != "" {
		row, err := s.ownedRow(ctx, msg.Msg.LifeId)
		if err != nil {
			return nil, err
		}
		rows = []store.Life{row}
	} else {
		all, err := s.q.ListSouls(ctx, soulID(ctx))
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
		rows = all
	}
	var visits []cycleVisit
	for _, r := range rows {
		visits = append(visits, rowVisits(r)...)
	}
	return connect.NewResponse(s.cycleMap(visits, msg.Msg.LifeId != "")), nil
}

func (s *Service) cycleMap(visits []cycleVisit, oneSoul bool) *pb.GetCycleMapResponse {
	w := s.c.World
	out := &pb.GetCycleMapResponse{Lives: int32(len(visits))}
	for _, p := range cyclePeriods {
		out.Periods = append(out.Periods, p.label)
	}
	born := map[string][]int32{}
	faiths := map[string]int32{}
	realms := map[string]int32{}
	for _, v := range visits {
		if born[v.Territory] == nil {
			born[v.Territory] = make([]int32, len(cyclePeriods))
		}
		born[v.Territory][cyclePeriod(v.Year)]++
		if v.Faith != "" {
			faiths[v.Faith]++
		}
		seen := map[string]bool{}
		for _, id := range v.Realms {
			if !seen[id] { // a Realm counts once per Life
				seen[id] = true
				realms[id]++
			}
		}
	}

	// The rarest unmet cell: the fewest births a year on average, over the years a new Life can be born in.
	bestT, bestP, best := "", -1, 0.0
	for _, t := range w.Territories {
		counts := born[t.ID]
		if counts == nil {
			counts = make([]int32, len(cyclePeriods))
		}
		out.Territories = append(out.Territories, &pb.CycleTerritory{Id: t.ID, Name: t.NameAt(w.LastBirth), Lives: counts})
		for i, p := range cyclePeriods {
			from, to := max(p.from, w.From), min(p.to, w.LastBirth)
			if counts[i] > 0 || from > to {
				continue
			}
			sum := 0.0
			for y := from; y <= to; y++ {
				sum += t.At(y).Births
			}
			if mean := sum / float64(to-from+1); bestP < 0 || mean < best {
				bestT, bestP, best = t.ID, i, mean
			}
		}
	}
	if bestP >= 0 {
		t := w.Territory(bestT)
		place := fmt.Sprintf("%s (%s)", t.NameAt(max(cyclePeriods[bestP].from, w.From)), cyclePeriods[bestP].label)
		if oneSoul {
			out.Rarest = "Nơi hiếm có nhất mà Linh hồn này chưa từng sinh ra: " + place + "."
		} else {
			out.Rarest = "Nơi hiếm có nhất mà chưa Linh hồn nào của bạn sinh ra: " + place + "."
		}
		out.RarestTerritory, out.RarestPeriod = bestT, int32(bestP)
	}

	for id, n := range faiths {
		out.Faiths = append(out.Faiths, &pb.CycleCount{Id: id, Count: n})
	}
	slices.SortFunc(out.Faiths, func(a, b *pb.CycleCount) int { return strings.Compare(a.Id, b.Id) }) // not map order
	for _, c := range s.c.Afterlife.Cosmologies {
		cm := &pb.CycleCosmology{Id: c.ID, Name: c.Name}
		for _, r := range s.c.Afterlife.Realms {
			if r.Cosmology == c.ID {
				cm.Realms = append(cm.Realms, &pb.CycleCount{Id: r.ID, Name: r.Name, Count: realms[r.ID]})
			}
		}
		out.Cosmologies = append(out.Cosmologies, cm)
	}
	return out
}
