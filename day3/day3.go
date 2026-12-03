package day3

import (
	"bufio"
	"io"
	"iter"
)

const treechar = '#'

type coord struct {
	x int
	y int
}

type treedata struct {
	coords map[coord]struct{}
	byRow  [][]coord
}

func CountSquares(data treedata, rotate bool) (total int) {
	for _, coords := range data.byRow {
		for _, pos := range coords {
			for rpos := range otherCornerSeq(pos, data) {
				if !rotate && (rpos.y != pos.y) {
					break
				}
				delta := coord{
					x: rpos.x - pos.x,
					y: rpos.y - pos.y,
				}
				if _, ok := data.coords[coord{x: pos.x - delta.y, y: pos.y + delta.x}]; !ok {
					continue
				}
				if _, ok := data.coords[coord{x: rpos.x - delta.y, y: rpos.y + delta.x}]; !ok {
					continue
				}
				total++
			}
		}
	}

	return total
}

func otherCornerSeq(topLeft coord, data treedata) iter.Seq[coord] {
	return func(yield func(coord) bool) {
		for _, row := range data.byRow[topLeft.y:] {
			for _, topRight := range row {
				if topLeft.x >= topRight.x {
					continue
				}
				if !yield(topRight) {
					return
				}
			}
		}
	}
}

func ParseInput(r io.Reader) treedata {
	data := treedata{
		coords: make(map[coord]struct{}),
		byRow:  make([][]coord, 0),
	}
	scanner := bufio.NewScanner(r)

	var row int
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		data.byRow = append(data.byRow, make([]coord, 0))
		for col, char := range line {
			if char != treechar {
				continue
			}
			pos := coord{x: col, y: row}
			data.coords[pos] = struct{}{}
			data.byRow[row] = append(data.byRow[row], pos)
		}
		row++
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return data
}
