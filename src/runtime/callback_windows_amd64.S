// Entry points for syscall.NewCallback. Entry i calls
// tinygo_windowsCallback(i, args). Each entry has 16 bytes, so that Go can
// compute its address.
.section .text.tinygo_callbackEntries,"ax"
.global tinygo_callbackEntries
.p2align 4
tinygo_callbackEntries:
.set index, 0
.rept 1024
    .p2align 4
    movl $index, %eax
    jmp  tinygo_callbackCommon
    .set index, index+1
.endr

.p2align 4
tinygo_callbackCommon:
.seh_proc tinygo_callbackCommon
    // Store the register arguments in the shadow space of the caller. They are
    // then in one array with the arguments on the stack.
    movq %rcx, 8(%rsp)
    movq %rdx, 16(%rsp)
    movq %r8,  24(%rsp)
    movq %r9,  32(%rsp)
    subq $40, %rsp
    .seh_stackalloc 40
    .seh_endprologue
    movl %eax, %ecx
    leaq 48(%rsp), %rdx
    callq tinygo_windowsCallback
    addq $40, %rsp
    retq
.seh_endproc
