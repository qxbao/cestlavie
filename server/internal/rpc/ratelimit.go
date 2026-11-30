package rpc

import (
	"context"
	"errors"
	"sync"
	"time"

	"connectrpc.com/connect"

	"cestlavie/server/gen/cestlavie/v1/cestlaviev1connect"
)

// perMinute is how many calls one client address may make each minute to the procedures that are public or that
// create rows. Play itself (Advance, Choose…) is not limited: it is owned and already serialised per Soul.
var perMinute = map[string]int{
	cestlaviev1connect.LifeServiceCreateGuestSoulProcedure:  10,
	cestlaviev1connect.LifeServiceStartLifeProcedure:        20,
	cestlaviev1connect.LifeServiceCreateLifeShareProcedure:  20,
	cestlaviev1connect.LifeServiceGetSharedLifeProcedure:    60,
	cestlaviev1connect.LifeServiceGetDailyLotProcedure:      60,
	cestlaviev1connect.LifeServiceReplaySharedLifeProcedure: 20,
}

var errRateLimited = connect.NewError(connect.CodeResourceExhausted, errors.New("rate_limited: too many requests, try again in a minute"))

// windowLimiter counts calls per (procedure, address) in fixed one-minute windows. The whole table is dropped when a
// window ends, so it never grows past one minute of clients.
type windowLimiter struct {
	mu     sync.Mutex
	window time.Time
	counts map[string]int
	now    func() time.Time
}

func (w *windowLimiter) allow(procedure, addr string, limit int) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if start := w.now().Truncate(time.Minute); !start.Equal(w.window) || w.counts == nil {
		w.window, w.counts = start, make(map[string]int)
	}
	key := procedure + "|" + addr
	w.counts[key]++
	return w.counts[key] <= limit
}

// clientAddr is the caller's address as the proxy saw it: the CF-Connecting-IP header. The server listens on
// loopback only, behind the Cloudflare tunnel (deploy/compose.yml), so the header cannot come from anyone else. A
// request without it (local dev, tests) is not limited.
func clientAddr(req connect.AnyRequest) string {
	return req.Header().Get("CF-Connecting-IP")
}

func rateLimit(w *windowLimiter) connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			addr := clientAddr(req)
			if limit, ok := perMinute[req.Spec().Procedure]; ok && addr != "" && !w.allow(req.Spec().Procedure, addr, limit) {
				return nil, errRateLimited
			}
			return next(ctx, req)
		}
	})
}
