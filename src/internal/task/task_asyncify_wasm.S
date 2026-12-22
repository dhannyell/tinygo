.globaltype __stack_pointer, i32
#ifdef __wasm_atomics__
.globaltype __tls_base, i32
.globaltype __tls_size, i32, immutable
.globaltype __tls_align, i32, immutable

.global tinygo_tls_size
.hidden tinygo_tls_size
.type tinygo_tls_size,@function
tinygo_tls_size: // func tlsSize() uintptr
    .functype tinygo_tls_size (i32) -> (i32)
    global.get __tls_size
    end_function

.global tinygo_tls_align
.hidden tinygo_tls_align
.type tinygo_tls_align,@function
tinygo_tls_align: // func tlsAlign() uintptr
    .functype tinygo_tls_align (i32) -> (i32)
    global.get __tls_align
    end_function
#endif

.functype start_unwind (i32) -> ()
.import_module start_unwind, asyncify
.import_name start_unwind, start_unwind
.functype stop_unwind () -> ()
.import_module stop_unwind, asyncify
.import_name stop_unwind, stop_unwind
.functype start_rewind (i32) -> ()
.import_module start_rewind, asyncify
.import_name start_rewind, start_rewind
.functype stop_rewind () -> ()
.import_module stop_rewind, asyncify
.import_name stop_rewind, stop_rewind

.global  tinygo_unwind
.hidden  tinygo_unwind
.type    tinygo_unwind,@function
tinygo_unwind: // func (state *stackState) unwind()
    .functype tinygo_unwind (i32) -> ()
    // Check if we are rewinding.
#ifdef __wasm_atomics__
    global.get __tls_base
    i32.const tinygo_rewinding@TLSREL
    i32.add
    i32.load8_u 0
#else
    i32.const 0
    i32.load8_u tinygo_rewinding
#endif
    if // if tinygo_rewinding {
    // Stop rewinding.
    call stop_rewind
#ifdef __wasm_atomics__
    global.get __tls_base
    i32.const tinygo_panic_rewinding@TLSREL
    i32.add
    i32.load8_u 0
#else
    i32.const 0
    i32.load8_u tinygo_panic_rewinding
#endif
    if
    // Trap as soon as the original frames have been reconstructed.
    unreachable
    end_if
#ifdef __wasm_atomics__
    global.get __tls_base
    i32.const tinygo_rewinding@TLSREL
    i32.add
    i32.const 0
    i32.store8 0
#else
    i32.const 0
    i32.const 0
    i32.store8 tinygo_rewinding // tinygo_rewinding = false;
#endif
    else
    // Save the C stack pointer (destination structure pointer is in local 0).
    local.get 0
    global.get __stack_pointer
    i32.store 4 // state.csp = getCurrentStackPointer()
    // Ask asyncify to unwind.
    // When resuming, asyncify will return this function with tinygo_rewinding set to true.
    local.get 0
    call start_unwind // asyncify.start_unwind(state)
    end_if
    return
    end_function

.global tinygo_launch
.hidden tinygo_launch
.type tinygo_launch,@function
tinygo_launch: // func (state *state) launch()
    .functype tinygo_launch (i32) -> ()
    // Switch to the goroutine's C stack.
    global.get __stack_pointer // prev := getCurrentStackPointer()
    local.get 0
    i32.load 12
    global.set __stack_pointer // setStackPointer(state.csp)
    // Get the argument pack and entry pointer.
    local.get 0
    i32.load 4 // args := state.args
    local.get 0
    i32.load 0 // fn := state.entry
    // Launch the entry function.
    call_indirect (i32) -> () // fn(args)
    // Stop unwinding.
    call stop_unwind
    // Restore the C stack.
    global.set __stack_pointer // setStackPointer(prev)
    return
    end_function

.global  tinygo_rewind
.hidden  tinygo_rewind
.type    tinygo_rewind,@function
tinygo_rewind: // func (state *state) rewind()
    .functype tinygo_rewind (i32) -> ()
    // Switch to the goroutine's C stack.
    global.get __stack_pointer // prev := getCurrentStackPointer()
    local.get 0
    i32.load 12
    global.set __stack_pointer // setStackPointer(state.csp)
    // Get the argument pack and entry pointer.
    local.get 0
    i32.load 4 // args := state.args
    local.get 0
    i32.load 0 // fn := state.entry
    // Prepare to rewind.
#ifdef __wasm_atomics__
    global.get __tls_base
    i32.const tinygo_rewinding@TLSREL
    i32.add
    i32.const 1
    i32.store8 0
#else
    i32.const 0
    i32.const 1
    i32.store8 tinygo_rewinding // tinygo_rewinding = true;
#endif
    local.get 0
    i32.const 8
    i32.add
    call start_rewind // asyncify.start_rewind(&state.stackState)
    // Launch the entry function.
    // This will actually rewind the call stack.
    call_indirect (i32) -> () // fn(args)
    // Stop unwinding.
    call stop_unwind
    // Restore the C stack.
    global.set __stack_pointer // setStackPointer(prev)
    return
    end_function

.global tinygo_panic_replay
.hidden tinygo_panic_replay
.type tinygo_panic_replay,@function
tinygo_panic_replay:
    .functype tinygo_panic_replay (i32, i32, i32) -> ()
    local.get 1
    local.get 0
    call_indirect (i32) -> ()
    return
    end_function

.global tinygo_set_panic_rewind_stack_pointer
.hidden tinygo_set_panic_rewind_stack_pointer
.type tinygo_set_panic_rewind_stack_pointer,@function
tinygo_set_panic_rewind_stack_pointer:
    .functype tinygo_set_panic_rewind_stack_pointer (i32, i32) -> ()
    local.get 0
    global.set __stack_pointer
    return
    end_function

        .hidden tinygo_rewinding                # @tinygo_rewinding
        .type   tinygo_rewinding,@object
#ifdef __wasm_atomics__
        .section        .tbss.tinygo_rewinding,"T",@
#else
        .section        .bss.tinygo_rewinding,"",@
#endif
        .globl  tinygo_rewinding
tinygo_rewinding:
        .int8   0                               # 0x0
        .size   tinygo_rewinding, 1

        .hidden tinygo_panic_rewinding
        .type   tinygo_panic_rewinding,@object
#ifdef __wasm_atomics__
        .section        .tbss.tinygo_panic_rewinding,"T",@
#else
        .section        .bss.tinygo_panic_rewinding,"",@
#endif
        .globl  tinygo_panic_rewinding
tinygo_panic_rewinding:
        .int8   0
        .size   tinygo_panic_rewinding, 1
