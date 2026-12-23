//go:build !gc.boehm

package runtime

import "unsafe"

// Cleanup is a handle to a cleanup call. This GC does not run cleanups.
type Cleanup struct{}

// Stop does nothing, because the cleanup never runs.
func (c Cleanup) Stop() {}

func addCleanup(ptr unsafe.Pointer, cleanup func()) Cleanup {
	return Cleanup{}
}
