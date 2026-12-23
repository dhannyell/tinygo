//go:build windows && amd64 && !scheduler.threads

package runtime

//export GetCurrentThreadId
func _GetCurrentThreadId() uint32

// callbackThread is the thread that runs all Go code.
var callbackThread uint32

func initCallbackThread() { callbackThread = _GetCurrentThreadId() }

func attachCallbackThread(stackTop uintptr) bool {
	if _GetCurrentThreadId() != callbackThread {
		runtimeFatal("callback on a thread that Go did not start: use -scheduler=threads")
	}
	return false
}

func detachCallbackThread() {}
