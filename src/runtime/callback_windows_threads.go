//go:build windows && amd64 && scheduler.threads

package runtime

import "internal/task"

func initCallbackThread() {}

// Windows can call back on a thread that Go did not start, such as an audio
// thread. The GC must know that thread while it runs Go code.
func attachCallbackThread(stackTop uintptr) bool { return task.AttachThread(stackTop) }

func detachCallbackThread() { task.DetachThread() }
