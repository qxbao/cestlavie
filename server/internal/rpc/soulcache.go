package rpc

import (
	"container/list"
	"fmt"
	"hash/fnv"
	"os"
	"sync"

	"google.golang.org/protobuf/proto"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/store"
)

// soulCacheSize is how many live Souls the server keeps between requests (ADR 0025).
const soulCacheSize = 32

// verifySoulCache reports whether every cache hit is replayed as well and compared, panicking when the two differ
// (CLV_SOULCACHE_VERIFY=1; the slow RPC tests set it). Read on each hit, so a test may set it in TestMain.
func verifySoulCache() bool { return os.Getenv("CLV_SOULCACHE_VERIFY") == "1" }

// soulCache keeps the Soul a request ended with, so the next request on the same Soul skips the replay of its whole
// log (ADR 0025). A Soul is taken out for a request and put back only when the request succeeded, so no two requests
// share one.
type soulCache struct {
	mu    sync.Mutex
	order *list.List // front: most recently put
	byID  map[[16]byte]*list.Element
}

// cachedSoul is a Soul with the log it stands on. atLog: its state is that of a replay of exactly that log (the last
// request ended on a logged action); otherwise it played on past the log to the next decision (an Advance).
type cachedSoul struct {
	id      [16]byte
	version string
	n       int
	hash    uint64
	last    string
	atLog   bool
	soul    *engine.Soul
}

func logHash(log []string) uint64 {
	h := fnv.New64a()
	for _, e := range log {
		h.Write([]byte(e))
		h.Write([]byte{0})
	}
	return h.Sum64()
}

// put keeps sl as the state of row's log after a successful request.
func (c *soulCache) put(row store.Life, version string, sl *engine.Soul, atLog bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.order == nil {
		c.order, c.byID = list.New(), map[[16]byte]*list.Element{}
	}
	if el, ok := c.byID[row.ID]; ok {
		c.order.Remove(el)
	}
	e := &cachedSoul{id: row.ID, version: version, n: len(row.Choices), hash: logHash(row.Choices), atLog: atLog, soul: sl}
	if e.n > 0 {
		e.last = row.Choices[e.n-1]
	}
	c.byID[row.ID] = c.order.PushFront(e)
	for c.order.Len() > soulCacheSize {
		old := c.order.Back()
		c.order.Remove(old)
		delete(c.byID, old.Value.(*cachedSoul).id)
	}
}

// drop forgets a Soul (deleted, restarted).
func (c *soulCache) drop(id [16]byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.byID[id]; ok {
		c.order.Remove(el)
		delete(c.byID, id)
	}
}

// take removes and returns the Soul kept for row when it is the state a replay of row's log for choice would build,
// brought to the decision choice answers; nil otherwise. A Soul at its log serves any request; one that played on
// past it serves only an answer to the decision it stopped at. An Afterlife spend just after a logged Advance stops
// that Advance early on replay, so it never comes from the cache.
func (c *soulCache) take(row store.Life, version, choice string) *engine.Soul {
	c.mu.Lock()
	el, ok := c.byID[row.ID]
	if ok {
		c.order.Remove(el)
		delete(c.byID, row.ID)
	}
	c.mu.Unlock()
	if !ok {
		return nil
	}
	e := el.Value.(*cachedSoul)
	if e.version != version || e.n != len(row.Choices) || e.hash != logHash(row.Choices) {
		return nil
	}
	switch {
	case e.atLog && choice == "":
	case e.atLog && !(engine.IsAfterlifeSpend(choice) && e.last == engine.AdvanceAction):
	case !e.atLog && choice != "" && engine.IsAnswer(choice):
	default:
		return nil
	}
	if choice != "" {
		e.soul.AdvanceForChoice(choice)
	}
	return e.soul
}

// checkCached compares a cache hit with a fresh replay (verify mode only).
func checkCached(row store.Life, cached, fresh *engine.Soul) {
	if string(snapshot(cached)) != string(snapshot(fresh)) || !proto.Equal(view(row, cached), view(row, fresh)) ||
		len(cached.PlayedYears()) != len(fresh.PlayedYears()) {
		panic(fmt.Sprintf("soul cache: the kept Soul of %x differs from its replay at action %d\ncached %s\nfresh  %s",
			row.ID, len(row.Choices), snapshot(cached), snapshot(fresh)))
	}
}
