package rpc

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"sync"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/encoding/protojson"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/store"
	"cestlavie/server/internal/store/sqlcgen"
)

// The share's Chronicle supplies the cutoff year when this replay mode is stored.
const shareThroughYear = "through_year"

// sharedPages keeps the share pages already built. A page is a function of the share (its action log is cut at
// ActionCount) and the content version, so it never goes stale; the cache only spares a public link from replaying
// the whole Soul on every visit. It is cleared when full rather than ordered by use: a cold page costs one replay.
type sharedPages struct {
	mu    sync.Mutex
	pages map[string]*pb.GetSharedLifeResponse
}

const maxSharedPages = 512

func (c *sharedPages) get(key string) *pb.GetSharedLifeResponse {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pages[key]
}

func (c *sharedPages) put(key string, page *pb.GetSharedLifeResponse) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.pages == nil || len(c.pages) >= maxSharedPages {
		c.pages = make(map[string]*pb.GetSharedLifeResponse)
	}
	c.pages[key] = page
}

func (s *Service) CreateLifeShare(ctx context.Context, req *connect.Request[pb.CreateLifeShareRequest]) (*connect.Response[pb.CreateLifeShareResponse], error) {
	row, err := s.ownedRow(ctx, req.Msg.LifeId)
	if err != nil {
		return nil, err
	}
	no := int(req.Msg.LifeNo)
	record, status, err := s.shareRecord(row, no)
	if err != nil {
		return nil, err
	}
	replayMode := string(status)
	displayed := record.BirthYear + record.Age
	if req.Msg.DisplayedYear != nil {
		displayed = int(req.Msg.GetDisplayedYear())
	} else if status == engine.Running || status == engine.Deciding {
		// Older clients do not tell us which part of the current stretch they have seen; a finished
		// Life was seen whole.
		displayed = record.BirthYear
	}
	if displayed < record.BirthYear {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("displayed year precedes birth"))
	}
	if displayed < record.BirthYear+record.Age {
		if row.ContentVersion != s.c.Version {
			return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("cannot replay the requested year"))
		}
		_, record, err = engine.ReplaySoulLife(s.c, uint64(row.Seed), originalBirth(row), row.Choices, no,
			engine.LifePosition{Year: displayed, ThroughYear: true})
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
		replayMode = shareThroughYear
	}
	chronicle, err := protojson.Marshal(s.chronicleLife(record))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	name := ""
	if no == 1 {
		name = row.FirstLifeName
	}
	id := rand.Text()
	if err := s.q.CreateLifeShare(ctx, sqlcgen.CreateLifeShareParams{
		KeyHash: hashToken(id), LifeID: row.ID, LifeNo: int32(no), ActionCount: int32(len(row.Choices)),
		Seed: int64(engine.LifeSeed(uint64(row.Seed), no)), BirthYear: int32(record.BirthYear),
		Territory: record.Territory, FirstLifeName: name, ContentVersion: row.ContentVersion, Chronicle: chronicle,
		LifeStatus: replayMode,
	}); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&pb.CreateLifeShareResponse{ShareId: id}), nil
}

func (s *Service) shareRecord(row store.Life, no int) (engine.LifeRecord, engine.Status, error) {
	if row.ContentVersion == s.c.Version {
		var saved struct {
			Lives  int           `json:"lives"`
			Year   int           `json:"year"`
			Stage  engine.Stage  `json:"stage"`
			Status engine.Status `json:"life_status"`
		}
		if err := json.Unmarshal(row.Snapshot, &saved); err != nil {
			return engine.LifeRecord{}, "", connect.NewError(connect.CodeInternal, err)
		}
		var position engine.LifePosition
		if saved.Lives == no {
			position = engine.LifePosition{Year: saved.Year, Status: saved.Status}
			if position.Status == "" && saved.Stage != "" && saved.Stage != engine.StageLife {
				position.Status = engine.Dead // Older snapshots only stored the Cycle stage.
			}
		}
		life, record, err := engine.ReplaySoulLife(s.c, uint64(row.Seed), originalBirth(row), row.Choices, no, position)
		if err != nil {
			return engine.LifeRecord{}, "", connect.NewError(connect.CodeFailedPrecondition, err)
		}
		return record, life.Status(), nil
	}
	var records []engine.LifeRecord
	if err := json.Unmarshal(row.Chronicle, &records); err != nil {
		return engine.LifeRecord{}, "", connect.NewError(connect.CodeInternal, err)
	}
	for _, record := range records {
		if record.No == no {
			return record, engine.Dead, nil
		}
	}
	return engine.LifeRecord{}, "", connect.NewError(connect.CodeFailedPrecondition, errors.New("no saved Chronicle for this Life"))
}

func originalBirth(row store.Life) engine.Birth {
	return engine.Birth{Year: int(row.BirthYear), Territory: row.Territory, Name: row.FirstLifeName}
}

func (s *Service) lifeShare(ctx context.Context, id string) (sqlcgen.LifeShare, error) {
	share, err := s.q.GetLifeShare(ctx, hashToken(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return share, connect.NewError(connect.CodeNotFound, errors.New("no such shared Life"))
	}
	if err != nil {
		return share, connect.NewError(connect.CodeInternal, err)
	}
	return share, nil
}

func (s *Service) GetSharedLife(ctx context.Context, req *connect.Request[pb.GetSharedLifeRequest]) (*connect.Response[pb.GetSharedLifeResponse], error) {
	share, err := s.lifeShare(ctx, req.Msg.ShareId)
	if err != nil {
		return nil, err
	}
	key := share.KeyHash + "/" + s.c.Version
	if page := s.shared.get(key); page != nil {
		return sharedResponse(page), nil
	}
	msg := &pb.GetSharedLifeResponse{Chronicle: &pb.ChronicleLife{}}
	if err := protojson.Unmarshal(share.Chronicle, msg.Chronicle); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if share.ContentVersion == s.c.Version {
		row, err := s.q.GetSharedSoul(ctx, share.KeyHash)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
		if int(share.ActionCount) > len(row.Choices) {
			return nil, connect.NewError(connect.CodeInternal, errors.New("shared action log is incomplete"))
		}
		position := engine.LifePosition{
			Year: int(msg.Chronicle.BirthYear + msg.Chronicle.Age), Status: engine.Status(share.LifeStatus),
			ThroughYear: share.LifeStatus == shareThroughYear,
		}
		life, _, err := engine.ReplaySoulLife(s.c, uint64(row.Seed), originalBirth(row), row.Choices[:share.ActionCount], int(share.LifeNo), position)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
		msg.Replay = &pb.SharedLifeReplay{Year: int32(min(position.Year, life.Year())), Stats: statsPB(life.Stats())}
		for _, deed := range life.Deeds() {
			if content.HasHeavy(s.c.HeavyOf(deed.EventID), s.c.Safety.HideInShares) {
				continue // a line tagged suicide, sexual violence or abuse never goes on a share page
			}
			msg.Replay.Deeds = append(msg.Replay.Deeds, deedPB(deed))
		}
	}
	s.shared.put(key, msg)
	return sharedResponse(msg), nil
}

func sharedResponse(page *pb.GetSharedLifeResponse) *connect.Response[pb.GetSharedLifeResponse] {
	response := connect.NewResponse(page)
	response.Header().Set("Cache-Control", "private, no-store")
	return response
}

func (s *Service) ReplaySharedLife(ctx context.Context, req *connect.Request[pb.ReplaySharedLifeRequest]) (*connect.Response[pb.StartLifeResponse], error) {
	share, err := s.lifeShare(ctx, req.Msg.ShareId)
	if err != nil {
		return nil, err
	}
	return s.startLife(ctx, share.Seed, engine.Birth{
		Year: int(share.BirthYear), Territory: share.Territory, Name: share.FirstLifeName,
	}, false)
}
