package day3

import (
	"bufio"
	"io"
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

func CountSquares(data treedata) (total int) {
	for row, coords := range data.byRow {

		for idx, pos := range coords {
			if idx == len(coords)-1 {
				break // last remaining coord
			}

			for _, rpos := range coords[idx+1:] {
				size := rpos.x - pos.x
				// probe bottom points
				if _, ok := data.coords[coord{x: pos.x, y: row + size}]; !ok {
					continue
				}
				if _, ok := data.coords[coord{x: rpos.x, y: row + size}]; !ok {
					continue
				}
				total++
			}

		}
	}

	return total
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
