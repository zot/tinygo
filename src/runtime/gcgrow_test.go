//go:build (gc.conservative || gc.precise) && !baremetal && !tinygo.wasm && !nintendoswitch

package runtime_test

import (
	"runtime"
	"testing"
)

// These tests stop with a fatal out of memory error if they fail.

func TestGCAllocAcrossGrowth(t *testing.T) {
	if !runtime.GCAllocAcrossGrowth() {
		t.Skip("heap is too big")
	}
}

func TestGCAllocAfterHeadroomGrowth(t *testing.T) {
	if !runtime.GCAllocAfterHeadroomGrowth() {
		t.Skip("heap is too big")
	}
}
