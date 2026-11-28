// Package seedsearch finds the seed a test plays when its behaviour needs the shipped catalogue (ADR 0014): instead
// of pinning a seed that every new card moves, the test searches a range for a Life that shows the behaviour.
package seedsearch

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// First returns the lowest seed in [from, to] for which ok holds, and false when none does. The candidates run in
// parallel, one per goroutine and at most GOMAXPROCS at a time; seeds above a match already found are skipped, so
// the result is the same as a sequential scan.
func First(from, to uint64, ok func(seed uint64) bool) (uint64, bool) {
	if to < from {
		return 0, false
	}
	var best atomic.Uint64
	best.Store(to + 1)
	next := atomic.Uint64{}
	next.Store(from)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for {
				seed := next.Add(1) - 1
				if seed > to || seed >= best.Load() {
					return
				}
				if !ok(seed) {
					continue
				}
				for cur := best.Load(); seed < cur && !best.CompareAndSwap(cur, seed); cur = best.Load() {
				}
			}
		})
	}
	wg.Wait()
	if seed := best.Load(); seed <= to {
		return seed, true
	}
	return 0, false
}

// All returns, in order, every seed in [from, to] for which ok holds, running the candidates in parallel like First.
func All(from, to uint64, ok func(seed uint64) bool) []uint64 {
	if to < from {
		return nil
	}
	hit := make([]bool, to-from+1)
	next := atomic.Uint64{}
	next.Store(from)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for seed := next.Add(1) - 1; seed <= to; seed = next.Add(1) - 1 {
				hit[seed-from] = ok(seed)
			}
		})
	}
	wg.Wait()
	var out []uint64
	for i, h := range hit {
		if h {
			out = append(out, from+uint64(i))
		}
	}
	return out
}
