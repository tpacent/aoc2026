package day1_test

import (
	"aoc2026"
	"aoc2026/day1"
	"bufio"
	"io"
	"iter"
	"slices"
	"strconv"
	"testing"
)

func TestDay1Part1(t *testing.T) {
	testDay1(t, day1.MostFreq)
}

func TestDay1Part2(t *testing.T) {
	testDay1(t, day1.LeastFreq)
}

func testDay1(t *testing.T, cmp day1.FreqKind) {
	file, err := aoc2026.GetInputFile(1)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	seq := func(r io.Reader) iter.Seq[int] {
		scanner := bufio.NewScanner(file)
		return func(yield func(int) bool) {
			for scanner.Scan() {
				n, err := strconv.Atoi(scanner.Text())
				if err != nil {
					t.Fatal(err)
				}
				if !yield(n) {
					return
				}
			}
		}
	}(file)

	actual := day1.MultSlice(day1.FreqN(seq, 3, cmp))
	t.Log(actual)
}

var example1 = []int{
	57,
	57,
	55,
	57,
	76,
	78,
	57,
	45,
	43,
	78,
	43,
	76,
	43,
	78,
	57,
	45,
	57,
	76,
	43,
	43,
	76,
}

func TestExample1(t *testing.T) {
	const expected = 186276
	actual := day1.MultSlice(day1.FreqN(slices.Values(example1), 3, day1.MostFreq))
	if actual != expected {
		t.Fatal("unexpected value", actual)
	}
}
