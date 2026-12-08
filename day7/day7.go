package day7

import (
	"aoc2026"
	"bufio"
	"io"
	"iter"
	"maps"
	"strings"
)

func ParseInstructions(r io.Reader, loc *Locator) {
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		loc.Register(ParseInstruction(loc, scanner.Text()))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
}

func ParseInstruction(loc *Locator, s string) (string, Resolvable) {
	key, instr, ok := strings.Cut(s, " is ")
	if !ok {
		panic("invalid input")
	}

	fields := strings.Fields(instr)

	switch {
	case strings.HasPrefix(instr, "at"):
		return key, NewStaticResolvable(parseCoords(fields[len(fields)-1]))
	case strings.HasPrefix(instr, "between"):
		return key, NewBetweenResolvable(loc, fields[1], fields[3])
	case strings.Contains(instr, "from"):
		dx, dy := parseCoords(fields[0])
		return key, NewRelativeResolvable(loc, fields[2], dx, dy)
	}

	panic("invalid instruction")
}

func parseCoords(s string) (int, int) {
	sx, sy, ok := strings.Cut(s, ",")
	if !ok {
		panic("invalid input")
	}
	return aoc2026.MustAtoi(sx), aoc2026.MustAtoi(sy)
}

func NewLocator() *Locator {
	return &Locator{
		instructions: make(map[string]Resolvable),
	}
}

type Locator struct {
	instructions map[string]Resolvable
}

func (l *Locator) Register(key string, r Resolvable) {
	l.instructions[key] = r
}

func (l *Locator) All() iter.Seq[string] {
	return maps.Keys(l.instructions)
}

func (l *Locator) Resolve(key string) (int, int, bool) {
	if resolver, found := l.instructions[key]; found {
		x, y := resolver()
		return x, y, true
	}
	return -1, -1, false
}

type Resolvable func() (x, y int)

func NewStaticResolvable(x, y int) Resolvable {
	return func() (int, int) {
		return x, y
	}
}

func NewRelativeResolvable(locator *Locator, pivot string, dx, dy int) Resolvable {
	cx, cy := -1, -1
	resolved := false

	return func() (int, int) {
		if !resolved {
			resolved = true
			x, y, ok := locator.Resolve(pivot)
			if ok {
				cx = x + dx
				cy = y + dy
			}
		}

		return cx, cy
	}
}

func NewBetweenResolvable(locator *Locator, a, b string) Resolvable {
	cx, cy := -1, -1
	resolved := false

	return func() (x int, y int) {
		if !resolved {
			resolved = true
			ax, ay, aok := locator.Resolve(a)
			bx, by, bok := locator.Resolve(b)
			if aok && bok {
				cx = (ax + bx) / 2
				cy = (ay + by) / 2
			}
		}

		return cx, cy
	}
}
