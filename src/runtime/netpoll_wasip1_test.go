//go:build wasip1 && !wasip3 && gc.precise && (scheduler.tasks || scheduler.asyncify)

package runtime_test

import (
	"runtime"
	"testing"
	"time"
	_ "unsafe"
)

//go:linkname pollTestWaitWrite internal/poll.pollTestWaitWrite
func pollTestWaitWrite(sysfd int, d time.Duration) error

// A deadline timer can fire just after its wait is done. Its callback must not
// use a wait that the GC has freed, which crashes the scheduler.
func TestPollDeadlineDuringGC(t *testing.T) {
	const stdout = 1
	var reused [64]*[4]uint32
	for i := range 1000 {
		// Stdout is ready at once, so many waits end close to the deadline.
		pollTestWaitWrite(stdout, time.Duration(1+i%100)*time.Microsecond)
		// Free the wait and reuse its memory before the callback can run.
		runtime.GC()
		for j := range reused {
			reused[j] = new([4]uint32)
		}
		runtime.Gosched()
		for _, obj := range reused {
			if *obj != [4]uint32{} {
				t.Fatalf("the timer callback changed another object in round %d", i)
			}
		}
	}
}
