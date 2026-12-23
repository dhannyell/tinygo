package main

// Go callbacks on threads that Windows starts. They need the threads scheduler.

import (
	"runtime"
	"sync/atomic"
	"syscall"
)

func main() {
	var sum, bad atomic.Uint32
	work := syscall.NewCallback(func(n uintptr) uintptr {
		kept := make([][]uint32, 64)
		for i := range kept {
			kept[i] = make([]uint32, 256)
			for j := range kept[i] {
				kept[i][j] = uint32(n)
			}
			if i%16 == 0 {
				runtime.GC()
			}
		}
		for _, s := range kept {
			for _, v := range s {
				if v != uint32(n) {
					bad.Add(1)
				}
			}
		}
		sum.Add(uint32(n))
		return 0
	})
	createThread := syscall.MustLoadDLL("kernel32.dll").MustFindProc("CreateThread")
	for round := 0; round < 10; round++ {
		var handles [8]syscall.Handle
		for i := range handles {
			h, _, err := createThread.Call(0, 0, work, uintptr(i+1), 0, 0)
			if h == 0 {
				panic(err)
			}
			handles[i] = syscall.Handle(h)
		}
		for _, h := range handles {
			runtime.GC()
			syscall.WaitForSingleObject(h, syscall.INFINITE)
			syscall.CloseHandle(h)
		}
	}
	println("threads:", sum.Load(), bad.Load(), runtime.NumGoroutine())
}
