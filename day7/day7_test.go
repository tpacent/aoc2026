package day7_test

import (
	"aoc2026"
	"aoc2026/day7"
	"testing"
)

func TestDay7Part1(t *testing.T) {
	file, err := aoc2026.GetInputFile(7)
	aoc2026.ChkErr(t, err)
	loc := day7.NewLocator()
	day7.ParseInstructions(file, loc)
	x, y, _ := loc.Resolve("SHOVEL")
	t.Logf("%d,%d", x, y)
}

func TestDay7Part2(t *testing.T) {
	// TODO
}
