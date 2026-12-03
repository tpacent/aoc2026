package day3_test

import (
	"aoc2026"
	"aoc2026/day3"
	"bytes"
	"fmt"
	"testing"
)

func TestDay1Part1(t *testing.T) {
	testDay3(t, false)
}

func TestDay1Part2(t *testing.T) {
	testDay3(t, true)
}

func testDay3(t *testing.T, rotate bool) {
	file, err := aoc2026.GetInputFile(3)
	aoc2026.ChkErr(t, err)
	defer file.Close()
	data := day3.ParseInput(file)
	t.Log(day3.CountSquares(data, rotate))
}

const exampleOne = `
#####
#####
#####
#####
#####
`

const exampleTwo = `
#######
#######
#######
#######
#######
#######
#######
`

func TestExample(t *testing.T) {
	tcases := []struct {
		input    []byte
		rotate   bool
		expected int
	}{
		{
			input:    []byte(exampleOne),
			rotate:   false,
			expected: 30,
		},
		{
			input:    []byte(exampleTwo),
			rotate:   true,
			expected: 196,
		},
	}

	for idx, tcase := range tcases {
		t.Run(fmt.Sprintf("case %d", idx), func(t *testing.T) {
			data := day3.ParseInput(bytes.NewReader(tcase.input))
			actual := day3.CountSquares(data, tcase.rotate)
			if actual != tcase.expected {
				t.Log("expected", tcase.expected, "got", actual)
			}
		})
	}
}
