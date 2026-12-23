//go:build scheduler.threads && windows

package task

// Stop-the-world without signals: the GC suspends each thread and reads its
// registers. The GC thread must not take a lock that a stopped thread can hold.

import "unsafe"

// threadRegs holds the CONTEXT of a stopped thread, aligned in task_threads.c.
// Registers can hold the only pointer to an object.
type threadRegs [156]uintptr

var (
	attachLock  PMutex
	attachFirst Task  // the task of a thread while it allocates its own
	idleTasks   *Task // tasks to use again, linked by Next
)

// AttachThread prepares a thread that Go did not start for Go code, until
// DetachThread. It returns false if the thread already runs a goroutine.
func AttachThread(stackTop uintptr) bool {
	if tinygo_task_current() != nil {
		return false
	}
	attachLock.Lock()
	if idleTasks == nil {
		// An allocation can start the GC, which needs a current task.
		addThread(&attachFirst, stackTop)
		idleTasks = &Task{}
		removeThread(&attachFirst)
	}
	// A global must refer to t until t is in activeTasks: before that, the GC
	// does not scan this stack.
	t := idleTasks
	*t = Task{Next: t.Next}
	addThread(t, stackTop)
	idleTasks = t.Next
	t.Next = nil
	attachLock.Unlock()
	return true
}

// DetachThread ends what AttachThread started.
func DetachThread() {
	t := Current()
	attachLock.Lock()
	t.Next = idleTasks
	idleTasks = t
	removeThread(t)
	attachLock.Unlock()
}

func addThread(t *Task, stackTop uintptr) {
	t.state.stackTop = stackTop
	tinygo_task_attach(t, &t.state.thread)
	activeTaskLock.Lock()
	t.state.QueueNext = activeTasks
	activeTasks = t
	activeTaskCount++
	activeTaskLock.Unlock()
}

func removeThread(t *Task) {
	exit(t)
	tinygo_task_detach()
}

//go:linkname tinygo_task_attach tinygo_task_attach
func tinygo_task_attach(t *Task, thread *threadID)

//export tinygo_task_detach
func tinygo_task_detach()

//go:noheap
func stopOtherThreads(current *Task) {
	gcState.Store(gcStateStopped)

	// SuspendThread does not wait, so suspend all threads before the first
	// wait. GetThreadContext returns when the thread is stopped.
	for t := activeTasks; t != nil; t = t.state.QueueNext {
		if t != current {
			tinygo_task_suspend(t.state.thread)
		}
	}
	for t := activeTasks; t != nil; t = t.state.QueueNext {
		if t != current {
			sp := tinygo_task_get_context(t.state.thread, unsafe.Pointer(&t.state.regs))
			if sp == 0 {
				runtimeFatal("could not stop thread for GC")
			}
			t.state.stackBottom = sp
		}
	}
}

//go:noheap
func resumeOtherThreads(current *Task) {
	gcState.Store(gcStateResumed)
	for t := activeTasks; t != nil; t = t.state.QueueNext {
		if t != current {
			tinygo_task_resume(t.state.thread)
		}
	}
}

//go:noheap
func markThreadRegs(t *Task) {
	start := uintptr(unsafe.Pointer(&t.state.regs))
	markRoots(start, start+unsafe.Sizeof(t.state.regs))
}

//export tinygo_task_suspend
func tinygo_task_suspend(threadID)

//export tinygo_task_get_context
func tinygo_task_get_context(thread threadID, buf unsafe.Pointer) uintptr

//export tinygo_task_resume
func tinygo_task_resume(threadID)
