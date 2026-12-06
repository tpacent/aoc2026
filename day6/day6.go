package day6

import (
	"aoc2026"
	"bufio"
	"io"
	"maps"
	"slices"
	"strings"
)

type Node struct {
	Id    int
	Conns map[int]*Node
}

type Grid map[int]*Node

func (g *Grid) AddNode(id int, edges []int) {
	for _, id := range append(edges, id) {
		if _, ok := (*g)[id]; ok {
			continue
		}
		(*g)[id] = &Node{Id: id, Conns: make(map[int]*Node, 4)}
	}

	node := (*g)[id]
	for _, conn := range edges {
		other := (*g)[conn]
		node.Conns[other.Id] = other
		other.Conns[node.Id] = node
	}
	(*g)[id] = node
}

func FindCorner(grid Grid) *Node {
	for _, node := range grid {
		if len(node.Conns) == 2 {
			return node
		}
	}
	panic("unreachable")
}

func BruteforceTableOrientationItsFastAnyway(grid Grid, constraints map[int][2]int) (*aoc2026.Table[int], int, int) {
	for {
		table := ToTable(grid) // random orientation
		pointID := slices.Collect(maps.Keys(constraints))[0]
		px, py := table.Find(pointID)
		t := constraints[pointID]
		dx := t[0] - px
		dy := t[1] - py
		matches := 0
		for id, coords := range constraints {
			x, y := table.Find(id)
			if x+dx == coords[0] && y+dy == coords[1] {
				matches++
			}
		}
		if matches == len(constraints) {
			return table, dx, dy
		}
	}
}

func ToTable(grid Grid) *aoc2026.Table[int] {
	corner := FindCorner(grid)
	next := slices.Collect(maps.Values(corner.Conns))
	xRow := WalkEdge(corner, map[int]struct{}{next[0].Id: {}})
	yRow := WalkEdge(corner, map[int]struct{}{next[1].Id: {}})
	table := aoc2026.NewTable[int](len(xRow), len(yRow))
	visited := map[int]struct{}{}
	for col, value := range xRow {
		table.Set(col, 0, value)
		visited[value] = struct{}{}
	}
	for row, value := range yRow {
		table.Set(0, row, value)
		visited[value] = struct{}{}
	}
	for y := 1; y < len(yRow); y++ {
		for x := 1; x < len(xRow); x++ {
			if table.Get(x, y) > 0 {
				continue
			}

			commonID := findCommonID(grid, visited, table.Get(x-1, y), table.Get(x, y-1))
			visited[commonID] = struct{}{}
			table.Set(x, y, commonID)
		}
	}

	return table
}

func findCommonID(grid Grid, visited map[int]struct{}, a, b int) int {
	for _, aConn := range grid[a].Conns {
		for _, bConn := range grid[b].Conns {
			if aConn.Id == bConn.Id {
				if _, ok := visited[aConn.Id]; !ok {
					return aConn.Id
				}
			}
		}
	}

	return -1
}

func WalkEdge(node *Node, visited map[int]struct{}) (edge []int) {
	edge = append(edge, node.Id)

	for {
		visited[node.Id] = struct{}{}
		var next *Node
		for _, n := range node.Conns {
			if _, ok := visited[n.Id]; ok {
				continue
			}
			if next == nil || len(n.Conns) < len(next.Conns) {
				next = n
			}
		}
		node = next
		edge = append(edge, node.Id)
		if len(node.Conns) == 2 {
			break
		}
	}

	return
}

func ParseInput(r io.Reader) Grid {
	grid := make(Grid)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		grid.AddNode(ParseNode(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return grid
}

func ParseNode(line string) (id int, conns []int) {
	ident, edges, ok := strings.Cut(line, "-")
	if !ok {
		panic("invalid input")
	}
	for edge := range strings.SplitSeq(edges, ",") {
		conns = append(conns, aoc2026.MustAtoi(edge))
	}
	return aoc2026.MustAtoi(ident), conns
}
