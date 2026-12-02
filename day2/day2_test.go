package day2_test

import (
	"aoc2026"
	"aoc2026/day2"
	"bytes"
	"testing"
)

func TestDay2Part1(t *testing.T) {
	testDay2(t, day2.WrapNoop)
}

func TestDay2Part2(t *testing.T) {
	testDay2(t, day2.Rearrange)
}

func testDay2(t *testing.T, wrap day2.BatchSeqWrap) {
	file, err := aoc2026.GetInputFile(2)
	aoc2026.ChkErr(t, err)
	prg := wrap(day2.ReadInput(file))
	actual := day2.WalkDist(prg, 'r')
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
			seq := day2.ReadInput(bytes.NewReader(tcase.prog))
			actual := day2.WalkDist(seq, 'r')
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
			seq := day2.ReadInput(bytes.NewReader(tcase.prog))
			actual := day2.WalkDist(day2.Rearrange(seq), 'r')
			if actual != tcase.expected {
				t.Fatal("expected", tcase.expected, "got", actual)
			}
		})
	}
}
