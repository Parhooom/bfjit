package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

type OpKind byte

const (
	OP_INC          = '+'
	OP_DEC          = '-'
	OP_LEFT         = '<'
	OP_RIGHT        = '>'
	OP_INPUT        = ','
	OP_OUTPUT       = '.'
	OP_JMPIFZERO    = '['
	OP_JMPIFNONZERO = ']'
)

type Op struct {
	Kind    OpKind
	Operand int
}

type Lexer struct {
	Reader *bufio.Reader
	Pos    int
}

type run func(uintptr)

const JIT_MEMORY_CAP = 30_000

func isBfCmd(c byte) bool {
	return strings.Contains("+-<>,.[]", string(c))
}

func (l *Lexer) next() byte {
	var b byte
	var err error

	for b, err = l.Reader.ReadByte(); err == nil && !isBfCmd(b); b, err = l.Reader.ReadByte() {
		l.Pos += 1
	}

	if err != nil {
		return 0
	}

	l.Pos += 1
	return b
}

func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <input.bf>", args[0])
		fmt.Fprintf(os.Stderr, "ERROR: input file not provided\n")
		os.Exit(1)
	}

	ops := generateOps(args[1])

	data := jitCompile(ops)
	// interpret(ops)

	code, err := syscall.Mmap(
		-1,
		0,
		len(data),
		syscall.PROT_EXEC|syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not allocate executable memory: %s\n", err.Error())
		os.Exit(1)
	}
	defer syscall.Munmap(code)

	copy(code, data)

	memory := make([]byte, JIT_MEMORY_CAP)

	codeAddr := unsafe.Pointer(&code[0])
	funcVal := unsafe.Pointer(&codeAddr)

	fn := *(*run)(unsafe.Pointer(&funcVal))
	fn(uintptr(unsafe.Pointer(&memory[0])))
}

func generateOps(program string) []Op {
	f, err := os.Open(program)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %s\n", err.Error())
		os.Exit(1)
	}
	defer f.Close()

	reader := bufio.NewReader(f)
	l := Lexer{Reader: reader, Pos: 0}
	stack := make([]int, 0, 10)
	ops := make([]Op, 0, 10)

	c := l.next()
	for c != 0 {
		switch c {
		case '+', '-', '<', '>', ',', '.':
			count := 1
			s := l.next()

			for s == c {
				count += 1
				s = l.next()
			}

			op := Op{
				Kind:    OpKind(c),
				Operand: count,
			}

			ops = append(ops, op)
			c = s

		case '[':
			addr := len(ops)

			op := Op{
				Kind:    OpKind(c),
				Operand: 0,
			}

			ops = append(ops, op)
			stack = append(stack, addr)

			c = l.next()

		case ']':
			if len(stack) == 0 {
				fmt.Fprintf(os.Stderr, "%s [%d]: ERROR: Unbalanced loop\n", program, l.Pos)
				os.Exit(1)
			}

			addr := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			op := Op{
				Kind:    OpKind(c),
				Operand: addr + 1,
			}

			ops = append(ops, op)
			ops[addr].Operand = len(ops)

			c = l.next()
		}
	}

	return ops
}

type Backpatch struct {
	SrcByteAddr int
	DstOpIndex  int
}

func jitCompile(ops []Op) []byte {
	code := make([]byte, 0, 10)
	backpatches := make([]Backpatch, 0)
	addrs := make([]int, 0)

	code = append(code, 0x49, 0x89, 0xc4) // mov r12, rax

	for _, op := range ops {
		addrs = append(addrs, len(code))

		switch op.Kind {
		case OP_INC:
			code = append(code, []byte{0x41, 0x80, 0x04, 0x24, byte(op.Operand)}...) // add byte [r12], <operand>

		case OP_DEC:
			code = append(code, []byte{0x41, 0x80, 0x2c, 0x24, byte(op.Operand)}...) // sub byte [r12], <operand>

		case OP_LEFT:
			// sub r12, <operand>
			code = append(code, 0x49, 0x81, 0xec)
			code = binary.LittleEndian.AppendUint32(
				code, uint32(op.Operand),
			)

		case OP_RIGHT:
			// add r12, <operand>
			code = append(code, 0x49, 0x81, 0xc4)
			code = binary.LittleEndian.AppendUint32(
				code, uint32(op.Operand),
			)

		case OP_INPUT:
			panic("TODO: input is not implemented")

		case OP_OUTPUT:
			for i := 0; i < op.Operand; i++ {
				code = append(code, []byte{0x48, 0xc7, 0xc0, 0x01, 0x00, 0x00, 0x00}...) // mov rax, 1
				code = append(code, []byte{0x48, 0xc7, 0xc7, 0x01, 0x00, 0x00, 0x00}...) // mov rdi, 1
				code = append(code, []byte{0x4c, 0x89, 0xe6}...)                         // mov rsi, r12
				code = append(code, []byte{0x48, 0xc7, 0xc2, 0x01, 0x00, 0x00, 0x00}...) // mov rdx, 1
				code = append(code, []byte{0x0f, 0x05}...)                               // syscall
			}

		case OP_JMPIFZERO:
			code = append(code, []byte{0x41, 0x80, 0x3c, 0x24, 0x00}...)       // cmp byte [r12], 0
			code = append(code, []byte{0x0f, 0x84, 0x00, 0x00, 0x00, 0x00}...) // jz <operand>

			bp := Backpatch{
				SrcByteAddr: len(code),
				DstOpIndex:  op.Operand,
			}

			backpatches = append(backpatches, bp)

		case OP_JMPIFNONZERO:
			code = append(code, []byte{0x41, 0x80, 0x3c, 0x24, 0x00}...)       // cmp byte [r12], 0
			code = append(code, []byte{0x0f, 0x85, 0x00, 0x00, 0x00, 0x00}...) // jnz <operand>

			bp := Backpatch{
				SrcByteAddr: len(code),
				DstOpIndex:  op.Operand,
			}

			backpatches = append(backpatches, bp)
		}
	}

	addrs = append(addrs, len(code))
	code = append(code, 0xc3) // ret

	// for i := 0; i < len(backpatches); i++ {
	// 	fmt.Printf("%d: src = %d, dst = %d\n", i, backpatches[i].SrcByteAddr, backpatches[i].DstOpIndex)
	// }

	for _, bp := range backpatches {
		binary.LittleEndian.PutUint32(
			code[bp.SrcByteAddr-4:bp.SrcByteAddr],
			uint32(addrs[bp.DstOpIndex]-bp.SrcByteAddr),
		)
	}

	return code
}

func interpret(ops []Op) {
	memory := make([]byte, 1, 10)
	memPtr := 0
	opsPtr := 0

	for opsPtr < len(ops) {
		op := ops[opsPtr]

		switch ops[opsPtr].Kind {
		case OP_INC:
			memory[memPtr] += byte(op.Operand)
			opsPtr += 1

		case OP_DEC:
			memory[memPtr] -= byte(op.Operand)
			opsPtr += 1

		case OP_LEFT:
			if memPtr < op.Operand {
				fmt.Fprintf(os.Stderr, "RUNTIME ERROR: Memory underflow\n")
				os.Exit(1)
			}
			memPtr -= op.Operand

			opsPtr += 1

		case OP_RIGHT:
			memPtr += op.Operand

			for memPtr >= len(memory) {
				memory = append(memory, 0)
			}

			opsPtr += 1

		case OP_INPUT:
			fmt.Fprintf(os.Stderr, "TODO: input is not implemented\n")
			os.Exit(1)

		case OP_OUTPUT:
			for i := 0; i < op.Operand; i += 1 {
				fmt.Printf("%c", memory[memPtr])
			}

			opsPtr += 1

		case OP_JMPIFZERO:
			if memory[memPtr] == 0 {
				opsPtr = op.Operand
			} else {
				opsPtr += 1
			}

		case OP_JMPIFNONZERO:
			if memory[memPtr] != 0 {
				opsPtr = op.Operand
			} else {
				opsPtr += 1
			}
		}
	}
}
