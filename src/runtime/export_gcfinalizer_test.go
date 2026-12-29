//go:build gc.conservative || gc.precise

package runtime

import "unsafe"

// GCIsFree returns whether the memory at ptr is free.
func GCIsFree(ptr unsafe.Pointer) bool {
	gcLock.Lock()
	free := blockFromAddr(uintptr(ptr)).state() == blockStateFree
	gcLock.Unlock()
	return free
}
