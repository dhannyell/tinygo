package main

// Callbacks from C, and the errors of the DLL loader.

import "syscall"

func main() {
	nine := syscall.NewCallback(func(a, b, c, d, e, f, g, h, i uintptr) uintptr {
		return a + 2*b + 3*c + 4*d + 5*e + 6*f + 7*g + 8*h + 9*i
	})
	r, _, _ := syscall.SyscallN(nine, 1, 10, 100, 1000, 10000, 100000, 1000000, 10000000, 100000000)
	println("nine arguments:", int(r))

	base := uintptr(40)
	add := func(a uintptr) uintptr { return base + a }
	cb := syscall.NewCallback(add)
	r, _, _ = syscall.SyscallN(cb, 2)
	println("closure:", int(r), "same entry:", cb == syscall.NewCallback(add), "other entry:", cb != nine)

	_, err := syscall.LoadLibrary("tinygo-no-such-library.dll")
	println("missing library:", err == syscall.ERROR_MOD_NOT_FOUND)
	kernel32 := syscall.MustLoadDLL("kernel32.dll")
	_, err = kernel32.FindProc("TinyGoNoSuchProc")
	println("missing function:", err != nil)
}
