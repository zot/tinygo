//go:build scheduler.threads && (gc.conservative || gc.precise)

package runtime_test

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"
)

type finalizerTestObj struct {
	id, inverse uintptr
}

var finalizerTestRuns, finalizerTestFailures atomic.Uint32

//go:noinline
func setTestFinalizers(n uintptr) {
	for id := range n {
		runtime.SetFinalizer(&finalizerTestObj{id, ^id}, func(obj *finalizerTestObj) {
			if runtime.GCIsFree(unsafe.Pointer(obj)) || obj.inverse != ^obj.id {
				finalizerTestFailures.Add(1)
			}
			finalizerTestRuns.Add(1)
		})
	}
}

// A finalizer must get an object that is still allocated, even if another
// thread runs the GC just before the finalizer starts.
func TestFinalizerDuringGC(t *testing.T) {
	finalizerTestRuns.Store(0)
	finalizerTestFailures.Store(0)
	var stop atomic.Bool
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for !stop.Load() {
				runtime.GC()
				// Let the other threads take the heap lock.
				time.Sleep(200 * time.Microsecond)
			}
		}()
	}

	const batch = 1000
	deadline := time.Now().Add(500 * time.Millisecond)
	for finalizerTestFailures.Load() == 0 && time.Now().Before(deadline) {
		runs := finalizerTestRuns.Load()
		setTestFinalizers(batch)
		// The conservative stack scan can keep a few objects alive.
		for finalizerTestRuns.Load() < runs+batch/2 && time.Now().Before(deadline) {
			runtime.Gosched()
		}
	}
	stop.Store(true)
	wg.Wait()
	if n := finalizerTestFailures.Load(); n != 0 {
		t.Errorf("%d of %d finalizers got an object that was freed", n, finalizerTestRuns.Load())
	} else if finalizerTestRuns.Load() == 0 {
		t.Error("no finalizer ran")
	}
}
