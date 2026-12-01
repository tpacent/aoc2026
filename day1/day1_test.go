package day1_test

import (
	"aoc2026"
	"aoc2026/day1"
	"bufio"
	"fmt"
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
	aoc2026.ChkErr(t, err)
	defer file.Close()
	seq := func(r io.Reader) iter.Seq[int] {
		scanner := bufio.NewScanner(file)
		defer aoc2026.ChkErr(t, scanner.Err())
		return func(yield func(int) bool) {
			for scanner.Scan() {
				n, err := strconv.Atoi(scanner.Text())
				aoc2026.ChkErr(t, err)
				if !yield(n) {
					return
				}
			}
		}
	}(file)
	actual := day1.MultSlice(day1.FreqN(seq, 3, cmp))
	t.Log(actual)
}

var example = []int{
	57, 57, 55, 57, 76, 78,
	57, 45, 43, 78, 43, 76,
	43, 78, 57, 45, 57, 76,
	43, 43, 76,
}

var examplesData = []struct {
	kind     day1.FreqKind
	expected int
}{
	{
		kind:     day1.MostFreq,
		expected: 186276,
	},
	{
		kind:     day1.LeastFreq,
		expected: 193050,
	},
}

func TestExamples(t *testing.T) {
	for i, tcase := range examplesData {
		t.Run(fmt.Sprintf("example %d", i), func(t *testing.T) {
			actual := day1.MultSlice(day1.FreqN(slices.Values(example), 3, tcase.kind))
			if actual != tcase.expected {
				t.Fatal("expected", tcase.expected, "got", actual)
			}
		})
	}
}
