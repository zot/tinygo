//go:build (gc.conservative || gc.precise) && gcexp_lazysweep

package runtime_test

import (
	"runtime"
	"testing"
)

// This test stops with a fatal invalid pointer error if it fails.
func TestGCFreeAtSweepCursor(t *testing.T) {
	if !runtime.GCFreeAtSweepCursor() {
		t.Error("no object at the sweep cursor")
	}
}
