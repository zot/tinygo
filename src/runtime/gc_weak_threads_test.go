//go:build scheduler.threads && (gc.boehm || gc.conservative || gc.precise)

package runtime_test

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"weak"
)

//go:noinline
func makeDroppedWeaks(weaks *[32]weak.Pointer[weakTestObj]) {
	for i := range weaks {
		weaks[i] = weak.Make(&weakTestObj{a: i})
	}
}

// A strong pointer from Value must keep the object alive, even if another
// thread runs the GC at the same time.
func TestWeakPointerValueDuringGC(t *testing.T) {
	// With many threads, some get paused inside Value while the GC runs.
	const workers = 8
	var ready, cycles atomic.Int32
	var stop, failed atomic.Bool
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var weaks [32]weak.Pointer[weakTestObj]
			for !stop.Load() {
				makeDroppedWeaks(&weaks)
				cycle := cycles.Load()
				ready.Add(1)
				for cycles.Load() == cycle && !stop.Load() {
					for i := range weaks {
						p := weaks[i].Value()
						if p != nil && weaks[i].Value() == nil {
							failed.Store(true)
						}
						runtime.KeepAlive(p)
					}
				}
			}
		}()
	}

	deadline := time.Now().Add(500 * time.Millisecond)
	for !failed.Load() && time.Now().Before(deadline) {
		if ready.Load() < workers {
			runtime.Gosched()
			continue
		}
		ready.Store(0)
		runtime.GC()
		cycles.Add(1)
	}
	stop.Store(true)
	wg.Wait()
	if failed.Load() {
		t.Errorf("weak pointer cleared while the object is in use, in GC cycle %d", cycles.Load())
	}
}
