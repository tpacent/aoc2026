package day5_test

import (
	"aoc2026"
	"aoc2026/day5"
	"testing"
)

func TestDay5Part1(t *testing.T) {
	actual := day5.Calc(getOps(t), 3)
	t.Log(actual)
}

func TestDay5Part2(t *testing.T) {
	actual := day5.AllNums(getOps(t))
	t.Log(actual)
}

func getOps(t *testing.T) []day5.Op {
	data, err := aoc2026.ReadInput(5)
	aoc2026.ChkErr(t, err)
	return day5.ParseOps(string(data))
}

const example = "[9] [*9] [/2] [1->9] [oct] [bksp]"

func TestExample(t *testing.T) {
	const expected = 4268
	if actual := day5.Calc(day5.ParseOps(example), 3); actual != expected {
		t.Fatal("expected", expected, "got", actual)
	}
}

func TestExample2(t *testing.T) {
	const expected = 35332647
	if actual := day5.AllNums(day5.ParseOps(example)); actual != expected {
		t.Fatal("expected", expected, "got", actual)
	}
}
