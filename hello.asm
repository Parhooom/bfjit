; buf -> rax
; n   -> rbx

use64

SYS_write equ 1

    mov rdi, 1
    mov rsi, rax
    mov rdx, rbx
    mov rax, SYS_write
    syscall
    ret
