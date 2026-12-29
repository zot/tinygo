//go:build (gc.conservative || gc.precise) && !baremetal && !tinygo.wasm && !nintendoswitch

package runtime

// GCAllocAcrossGrowth allocates an object that only fits if the free space from
// more than one heap growth is joined. It returns false if the heap is too big.
func GCAllocAcrossGrowth() bool {
	oldMax := heapMaxSize
	if heapSize > oldMax/8 {
		return false
	}
	GC()
	heapMaxSize = heapSize * 8
	free(allocManual(heapSize * 4))
	heapMaxSize = oldMax
	return true
}

// GCAllocAfterHeadroomGrowth is like GCAllocAcrossGrowth, but the heap grows
// once, right after a collection that leaves less than half of it free.
func GCAllocAfterHeadroomGrowth() bool {
	oldMax := heapMaxSize
	// Most of the heap is one free range after this.
	if !GCAllocAcrossGrowth() || heapSize > oldMax/2 {
		return false
	}
	GC()
	heapMaxSize = (heapSize * 4 / 3) &^ 4095
	live := allocManual(heapSize / 20 * 12)
	free(allocManual(heapSize / 20 * 11))
	free(live)
	heapMaxSize = oldMax
	return true
}
