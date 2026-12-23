package main

import "runtime"

type object struct {
	id  int
	pad [6]int
}

const count = 100

var (
	cleaned   [count]int
	second    int
	stopped   int
	finalized int
	early     int
	revived   *object
	sink      int
)

//go:noinline
func register() {
	for i := range count {
		p := &object{id: i}
		runtime.AddCleanup(p, func(id int) { cleaned[id]++ }, i)
		// An object can have more than one cleanup, also on an inner pointer.
		runtime.AddCleanup(&p.pad[3], func(n int) { second += n }, 1)
		runtime.AddCleanup(p, func(n int) { stopped += n }, 1).Stop()
	}
}

// The finalizer makes the object reachable again, so the cleanup must wait.
//
//go:noinline
func registerRevived() {
	p := &object{id: 7}
	runtime.AddCleanup(p, func(int) {
		if revived != nil {
			early++
		}
		second = -1
	}, 0)
	runtime.SetFinalizer(p, func(p *object) {
		finalized++
		revived = p
	})
}

//go:noinline
func scrubStack(depth int) int {
	var buf [64]int
	for i := range buf {
		buf[i] = depth + i
	}
	if depth == 0 {
		return buf[sink&63]
	}
	return scrubStack(depth-1) + buf[depth&63]
}

func collect() {
	for range 20 {
		sink += scrubStack(40)
		runtime.GC()
		runtime.Gosched()
	}
}

func main() {
	register()
	collect()
	ran, twice := 0, 0
	for _, n := range cleaned {
		if n > 0 {
			ran++
		}
		if n > 1 {
			twice++
		}
	}
	// A conservative scan can keep a few objects.
	println("most ran:", ran > count*9/10, second > count*9/10)
	println("ran twice:", twice, "stopped:", stopped)

	registerRevived()
	collect()
	println("finalizer:", finalized, "cleanup waits:", second != -1)
	revived = nil
	collect()
	println("cleanup after finalizer:", second == -1, early)
}
