package day2_test

import (
	"aoc2026"
	"aoc2026/day2"
	"testing"
)

func TestDay2Part1(t *testing.T) {
	testDay2(t, false)
}

func TestDay2Part2(t *testing.T) {
	testDay2(t, true)
}

func testDay2(t *testing.T, rearrange bool) {
	prg, err := aoc2026.ReadInput(2)
	aoc2026.ChkErr(t, err)
	if rearrange {
		prg = day2.Rearrange(prg)
	}
	actual := day2.Distance(prg)
	t.Log(actual)
}

func TestExampleOne(t *testing.T) {
	tcases := []struct {
		prog     []byte
		expected int
	}{
		{prog: []byte("roygbv"), expected: 11},
		{prog: []byte("vbgyor"), expected: 30},
		{prog: []byte("vvvvvv"), expected: 35},
	}

	for _, tcase := range tcases {
		t.Run(string(tcase.prog), func(t *testing.T) {
			actual := day2.Distance(tcase.prog)
			if actual != tcase.expected {
				t.Fatal("expected", tcase.expected, "got", actual)
			}
		})
	}
}

func TestExampleTwo(t *testing.T) {
	tcases := []struct {
		prog     []byte
		expected int
	}{
		{prog: []byte("vrvbvg"), expected: 33},
		{prog: []byte("groovyyoyo"), expected: 55},
		{prog: []byte("roygbvroygbvroygbv"), expected: 103},
	}

	for _, tcase := range tcases {
		t.Run(string(tcase.prog), func(t *testing.T) {
			actual := day2.Distance(day2.Rearrange(tcase.prog))
			if actual != tcase.expected {
				t.Fatal("expected", tcase.expected, "got", actual)
			}
		})
	}
}
