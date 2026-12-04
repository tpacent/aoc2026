package day4_test

import (
	"aoc2026"
	"aoc2026/day4"
	"testing"
)

func TestDay4Part1(t *testing.T) {
	file, err := aoc2026.GetInputFile(4)
	aoc2026.ChkErr(t, err)
	var actual int
	for pattern := range aoc2026.ReadSeqBytes(file) {
		actual += day4.ShortestPattern(pattern)
	}
	t.Log(actual)
}

func TestDay4Part2(t *testing.T) {
	file, err := aoc2026.GetInputFile(4)
	aoc2026.ChkErr(t, err)
	pattern := make([]byte, 0)
	for chunk := range aoc2026.ReadSeqBytes(file) {
		pattern = append(pattern, chunk...)
	}
	actual := day4.ShortestPattern(pattern)
	t.Log(actual)
}

func TestExample(t *testing.T) {
	tcases := []struct {
		input    string
		expected int
	}{
		{input: "rgbrgbrgbr", expected: 3},
		{input: "?rv", expected: 2},
		{input: "o??v???y", expected: 5},
		{input: "??bg?v??", expected: 4},
		{input: "??b?????", expected: 1},
		{input: "???", expected: 1},
		{input: "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r", expected: 16},
	}

	for _, tcase := range tcases {
		t.Run(tcase.input, func(t *testing.T) {
			if actual := day4.ShortestPattern([]byte(tcase.input)); actual != tcase.expected {
				t.Fatal("expected", tcase.expected, "got", actual)
			}
		})
	}
}
