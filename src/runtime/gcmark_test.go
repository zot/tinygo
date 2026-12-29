//go:build (gc.conservative || gc.precise) && !baremetal && !nintendoswitch

package runtime_test

import (
	"runtime"
	"testing"
	"time"
)

var gcMarkObjects [4][]byte
var gcMarkRefs []*byte

// A GC must not walk a large object again for each pointer into it.
func TestGCManyPointersIntoLargeObjects(t *testing.T) {
	const size = 1 << 20
	const refs = 40000
	const step = size / refs
	for i := range gcMarkObjects {
		gcMarkObjects[i] = make([]byte, size)
	}
	gcMarkRefs = make([]*byte, refs)
	defer func() {
		gcMarkObjects = [len(gcMarkObjects)][]byte{}
		gcMarkRefs = nil
	}()

	// measure returns the time of a GC with pointer i at place(i).
	measure := func(place func(i int) (object, offset int)) time.Duration {
		for i := range gcMarkRefs {
			object, offset := place(i)
			gcMarkRefs[i] = &gcMarkObjects[object][offset]
		}
		best := time.Hour
		for i := 0; i < 5; i++ {
			start := time.Now()
			runtime.GC()
			best = min(best, time.Since(start))
		}
		return best
	}

	// The head is the last block, so these pointers need no walk.
	base := measure(func(i int) (int, int) { return 0, size - 1 })

	for _, test := range []struct {
		name  string
		place func(i int) (object, offset int)
	}{
		{"start", func(i int) (int, int) { return 0, 0 }},
		{"up", func(i int) (int, int) { return 0, i * step }},
		{"down", func(i int) (int, int) { return 0, size - 1 - i*step }},
		{"alternate", func(i int) (int, int) { return i % len(gcMarkObjects), 0 }},
	} {
		if d := measure(test.place); d > base*20+50*time.Millisecond {
			t.Errorf("%s: GC took %v, but %v with pointers to the end", test.name, d, base)
		}
	}
}
