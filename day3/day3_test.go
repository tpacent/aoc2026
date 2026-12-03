package day3_test

import (
	"aoc2026"
	"aoc2026/day3"
	"bytes"
	"testing"
)

func TestDay1Part1(t *testing.T) {
	file, err := aoc2026.GetInputFile(3)
	aoc2026.ChkErr(t, err)
	t.Log(day3.CountSquares(day3.ParseInput(file)))
}

const example = `
#####
#####
#####
#####
#####
`

func TestExample(t *testing.T) {
	src := bytes.NewReader([]byte(example))
	data := day3.ParseInput(src)
	actual := day3.CountSquares(data)
	if expected := 30; actual != expected {
		t.Log("expected", expected, "got", actual)
	}
}
