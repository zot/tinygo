//go:build (gc.conservative || gc.precise) && gcexp_lazysweep

package runtime

import "unsafe"

// GCFreeAtSweepCursor frees an object that starts at the sweep cursor while the
// sweep is stopped inside a dead object. It returns false if it can't get there.
func GCFreeAtSweepCursor() bool {
	GC()
	gcLock.Lock()
	_, largest := freeRangeStats(false)
	gcLock.Unlock()
	dead := allocManual(largest*bytesPerBlock - unsafe.Sizeof(objHeader{}))

	gcLock.Lock()
	runGC()
	// Unmark the object before the sweep starts, so that the sweep frees it.
	blockFromAddr(uintptr(dead)).findHead().unmark()
	var pending uintptr
	for sweepActive {
		sweepSome(1)
		_, largest = freeRangeStats(false)
		pending = uintptr(sweepFreeEnd - sweepCursor)
		if sweepActive && pending > largest && sweepCursor > 0 && (sweepCursor-1).state() == blockStateTail {
			break
		}
	}
	active, cursor := sweepActive, sweepCursor
	gcLock.Unlock()
	if !active {
		return false
	}

	// This takes all of the pending run.
	ptr := allocManual(pending*bytesPerBlock - unsafe.Sizeof(objHeader{}))
	atCursor := blockFromAddr(uintptr(ptr)) == cursor
	free(ptr)
	return atCursor
}
