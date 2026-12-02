package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type OpKind string

const (
	OP_INC          = "+"
	OP_DEC          = "-"
	OP_LEFT         = "<"
	OP_RIGHT        = ">"
	OP_INPUT        = ","
	OP_OUTPUT       = "."
	OP_JMPIFZERO    = "["
	OP_JMPIFNONZERO = "]"
)

type Op struct {
	Kind    OpKind
	Operand uint
}

type Lexer struct {
	Reader *bufio.Reader
	Pos    uint
}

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

type Memory struct {
	Items []byte
	Head  uint
}

func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <input.bf>", args[0])
		fmt.Fprintf(os.Stderr, "ERROR: input file not provided\n")
		os.Exit(1)
	}

	f, err := os.Open(args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %s\n", err.Error())
		os.Exit(1)
	}
	defer f.Close()

	reader := bufio.NewReader(f)
	l := Lexer{Reader: reader, Pos: 0}
	stack := make([]uint, 0, 10)
	ops := make([]Op, 0, 10)

	c := l.next()
	for c != 0 {
		switch c {
		case '+', '-', '<', '>', ',', '.':
			count := uint(1)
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
			addr := uint(len(ops))

			op := Op{
				Kind:    OpKind(c),
				Operand: 0,
			}

			ops = append(ops, op)
			stack = append(stack, addr)

			c = l.next()

		case ']':
			if len(stack) == 0 {
				fmt.Fprintf(os.Stderr, "%s [%d]: ERROR: Unbalanced loop\n", args[0], l.Pos)
				os.Exit(1)
			}

			addr := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			op := Op{
				Kind:    OpKind(c),
				Operand: addr + 1,
			}

			ops = append(ops, op)
			ops[addr].Operand = uint(len(ops))

			c = l.next()

		default:
		}
	}

	memory := Memory{
		Items: make([]byte, 0, 10),
		Head:  0,
	}

	memory.Items = append(memory.Items, 0)

	ip := uint(0)

	for ip < uint(len(ops)) {
		op := ops[ip]

		switch ops[ip].Kind {
		case OP_INC:
			memory.Items[memory.Head] += byte(op.Operand)
			ip += 1

		case OP_DEC:
			memory.Items[memory.Head] -= byte(op.Operand)
			ip += 1

		case OP_LEFT:
			if memory.Head < op.Operand {
				fmt.Fprintf(os.Stderr, "RUNTIME ERROR: Memory underflow\n")
				os.Exit(1)
			}
			memory.Head -= op.Operand

			ip += 1

		case OP_RIGHT:
			memory.Head += op.Operand

			for memory.Head >= uint(len(memory.Items)) {
				memory.Items = append(memory.Items, 0)
			}

			ip += 1

		case OP_INPUT:
			fmt.Fprintf(os.Stderr, "TODO: input is not implemented\n")
			os.Exit(1)

		case OP_OUTPUT:
			for i := uint(0); i < op.Operand; i += 1 {
				fmt.Printf("%c", memory.Items[memory.Head])
			}

			ip += 1

		case OP_JMPIFZERO:
			if memory.Items[memory.Head] == 0 {
				ip = op.Operand
			} else {
				ip += 1
			}

		case OP_JMPIFNONZERO:
			if memory.Items[memory.Head] != 0 {
				ip = op.Operand
			} else {
				ip += 1
			}
		}
	}

	// for i, v := range ops {
	// 	fmt.Printf("%d: %s (%d)\n", i, v.Kind, v.Operand)
	// }
}
