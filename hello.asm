; https://go.googlesource.com/go/+/refs/heads/master/src/cmd/compile/abi-internal.md#amd64-architecture
; buf -> rax
; n   -> rbx

use64

SYS_write equ 1
    
    ; cmp byte [r12], 0

    ; je 200

    ; syscall

    ; mov rdi, 1
    ; mov rsi, rax
    ; mov rdx, rbx
    ; mov rax, SYS_write
    ; syscall
    ret
