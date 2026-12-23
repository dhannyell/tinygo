package runtime

import (
	"internal/task"
	"sync/atomic"
	"unsafe"
)

// callbackMax is the number of entry points in callback_windows_amd64.S.
const (
	callbackMax     = 1024
	callbackMaxArgs = 9
)

type windowsCallback struct {
	fn   any // the Go function, to find it again
	call func(args *[callbackMaxArgs]uintptr) uintptr
}

// callbacks points to a list that never changes: a new callback makes a new
// list. Threads can then read it without a lock.
var (
	callbacks     atomic.Pointer[[]windowsCallback]
	callbacksLock task.PMutex
)

// compileCallback returns a C function that calls fn. Windows gives no
// signature, and TinyGo has none at run time, so fn must use only uintptr.
//
//go:linkname compileCallback syscall.compileCallback
func compileCallback(fn any, cleanstack bool) uintptr {
	call := callbackAdapter(fn)
	if call == nil {
		panic("compileCallback: want a function with up to 9 uintptr parameters and one uintptr result")
	}
	initCallbackThread()

	callbacksLock.Lock()
	defer callbacksLock.Unlock()
	var list []windowsCallback
	if p := callbacks.Load(); p != nil {
		list = *p
	}
	for i := range list {
		if sameFunc(list[i].fn, fn) {
			return callbackEntry(i)
		}
	}
	if len(list) == callbackMax {
		runtimeFatal("too many callback functions")
	}
	grown := make([]windowsCallback, len(list)+1)
	copy(grown, list)
	grown[len(list)] = windowsCallback{fn, call}
	callbacks.Store(&grown)
	return callbackEntry(len(list))
}

// sameFunc reports whether a and b, which hold functions, are the same closure.
func sameFunc(a, b any) bool {
	x, y := (*_interface)(unsafe.Pointer(&a)), (*_interface)(unsafe.Pointer(&b))
	return x.typecode == y.typecode && *(*[2]uintptr)(x.value) == *(*[2]uintptr)(y.value)
}

//go:extern tinygo_callbackEntries
var callbackEntries [callbackMax][16]byte

func callbackEntry(i int) uintptr {
	return uintptr(unsafe.Pointer(&callbackEntries[i]))
}

// windowsCallbackGo runs callback number index. args points to the C
// arguments, on the stack of the caller. The compiler moves this call to the
// goroutine stack when needed: see isCgoCallback.
//
//export tinygo_windowsCallback
func windowsCallbackGo(index uintptr, args *[callbackMaxArgs]uintptr) uintptr {
	attached := attachCallbackThread(uintptr(unsafe.Pointer(args)))
	result := (*callbacks.Load())[index].call(args)
	if attached {
		detachCallbackThread()
	}
	return result
}

func callbackAdapter(fn any) func(*[callbackMaxArgs]uintptr) uintptr {
	switch fn := fn.(type) {
	case func() uintptr:
		return func(a *[callbackMaxArgs]uintptr) uintptr { return fn() }
	case func(uintptr) uintptr:
		return func(a *[callbackMaxArgs]uintptr) uintptr { return fn(a[0]) }
	case func(uintptr, uintptr) uintptr:
		return func(a *[callbackMaxArgs]uintptr) uintptr { return fn(a[0], a[1]) }
	case func(uintptr, uintptr, uintptr) uintptr:
		return func(a *[callbackMaxArgs]uintptr) uintptr { return fn(a[0], a[1], a[2]) }
	case func(uintptr, uintptr, uintptr, uintptr) uintptr:
		return func(a *[callbackMaxArgs]uintptr) uintptr { return fn(a[0], a[1], a[2], a[3]) }
	case func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr:
		return func(a *[callbackMaxArgs]uintptr) uintptr { return fn(a[0], a[1], a[2], a[3], a[4]) }
	case func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr:
		return func(a *[callbackMaxArgs]uintptr) uintptr { return fn(a[0], a[1], a[2], a[3], a[4], a[5]) }
	case func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr:
		return func(a *[callbackMaxArgs]uintptr) uintptr { return fn(a[0], a[1], a[2], a[3], a[4], a[5], a[6]) }
	case func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr:
		return func(a *[callbackMaxArgs]uintptr) uintptr { return fn(a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7]) }
	case func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr:
		return func(a *[callbackMaxArgs]uintptr) uintptr {
			return fn(a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8])
		}
	}
	return nil
}
