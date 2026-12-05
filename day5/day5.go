package day5

import (
	"aoc2026"
	"strings"
)

func AllNums(ops []Op) (sum int) {
	used := make(map[int]struct{})
	for k := range walkOps(0, ops, &used) {
		sum += k
	}
	return
}

func walkOps(initial int, ops []Op, used *map[int]struct{}) map[int]struct{} {
	for _, op := range ops {
		value := op(initial)
		if value > 9999 {
			continue
		}
		if _, ok := (*used)[value]; ok {
			continue
		}
		(*used)[value] = struct{}{}
		walkOps(value, ops, used)
	}

	return *used
}

func Permute[T any](items []T, n int) (out [][]T) {
	if n == 0 {
		return make([][]T, 1)
	}

	for idx := range len(items) {
		for _, perm := range Permute(items, n-1) {
			item := append([]T{items[idx]}, perm...)
			out = append(out, item)
		}
	}

	return
}

func Calc(ops []Op, maxLen int) (value int) {
	usedNums := make(map[int]struct{})
	for size := range maxLen + 1 {
		perms := Permute(ops, size)
		for _, perm := range perms {
			n := ApplyOps(perm)
			if _, ok := usedNums[n]; ok {
				continue
			}
			value += n
			usedNums[n] = struct{}{}
		}
	}
	return
}

func ApplyOps(ops []Op) int {
	value := 0
	for _, op := range ops {
		value = op(value)
	}
	return value
}

func ParseOps(line string) (ops []Op) {
	for rawop := range strings.FieldsSeq(line) {
		ops = append(ops, parseOp(strings.Trim(rawop, "[]")))
	}
	return
}

func parseOp(token string) Op {
	switch {
	case token == "oct":
		return NewOctOp()
	case token == "bksp":
		return NewBkspOp()
	case token[0] == '/':
		return NewDivOp(aoc2026.MustAtoi(token[1:]))
	case token[0] == '*':
		return NewMulOp(aoc2026.MustAtoi(token[1:]))
	case strings.Contains(token, "->"):
		left, right, _ := strings.Cut(token, "->")
		return NewReplaceOp(
			aoc2026.MustAtoi(left),
			aoc2026.MustAtoi(right),
		)
	default:
		return NewAppendOp(aoc2026.MustAtoi(token))
	}

}

type Op func(int) int

func NewAppendOp(n int) Op {
	return func(value int) int {
		return value*10 + n
	}
}

func NewMulOp(n int) Op {
	return func(value int) int {
		return value * n
	}
}

func NewDivOp(n int) Op {
	return func(value int) int {
		return value / n
	}
}

func NewReplaceOp(old, new int) Op {
	return func(value int) (n int) {
		pos := 1
		for {
			digit := value % 10
			if digit == old {
				digit = new
			}
			n += digit * pos
			value /= 10
			if value == 0 {
				break
			}
			pos *= 10
		}
		return
	}
}

func NewOctOp() Op {
	return func(value int) (n int) {
		pos := 1
		for {
			n += (value % 8) * pos
			value /= 8
			if value == 0 {
				break
			}
			pos *= 10
		}
		return
	}
}

func NewBkspOp() Op {
	return func(value int) int {
		return value / 10
	}
}
