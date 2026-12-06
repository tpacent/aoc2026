package day6_test

import (
	"aoc2026"
	"aoc2026/day6"
	"strings"
	"testing"
)

func TestDay6Part1(t *testing.T) {
	file, err := aoc2026.GetInputFile(6)
	aoc2026.ChkErr(t, err)
	table := day6.ToTable(day6.ParseInput(file))
	actual := table.Get(table.Width()/2, table.Height()/2)
	t.Log(actual)
}

func TestDay6Part2(t *testing.T) {
	file, err := aoc2026.GetInputFile(6)
	aoc2026.ChkErr(t, err)
	grid := day6.ParseInput(file)
	table, dx, dy := day6.BruteforceTableOrientationItsFastAnyway(grid, map[int][2]int{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	})
	x, y := table.Find(2026)
	t.Log(x+dx, y+dy)
}

const example = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

func TestExample(t *testing.T) {
	grid := day6.ParseInput(strings.NewReader(example))
	table := day6.ToTable(grid)
	actual := table.Get(table.Width()/2, table.Height()/2)
	if actual != 6 {
		t.Fatal("expected", 6, "got", actual)
	}
}
