package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

type run func(buf unsafe.Pointer, n uint64)

func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <input.bin>", args[0])
		fmt.Fprintf(os.Stderr, "ERROR: input file not provided\n")
		os.Exit(1)
	}

	b, err := os.ReadFile(args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR, %s\n", err.Error())
		os.Exit(1)
	}

	code, err := syscall.Mmap(
		-1,
		0,
		len(b),
		syscall.PROT_EXEC|syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not allocate executable memory: %s\n", err.Error())
		os.Exit(1)
	}
	defer syscall.Munmap(code)

	copy(code, b)

	msg := []byte("asm\n")
	msgLen := uint64(len(msg))

	codeAddr := unsafe.Pointer(&code[0])
	funcVal := unsafe.Pointer(&codeAddr)

	fn := *(*run)(unsafe.Pointer(&funcVal))
	fn(unsafe.Pointer(&msg[0]), msgLen)

	fmt.Println("go")
}
