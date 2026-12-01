package day1

import (
	"iter"
	"slices"
)

type itemStat struct {
	key int
	val int
}

type FreqKind func(a, b itemStat) int

var LeastFreq FreqKind = func(a, b itemStat) int {
	return a.val - b.val
}

var MostFreq FreqKind = func(a, b itemStat) int {
	return b.val - a.val
}

func FreqN(items iter.Seq[int], n int, cmp FreqKind) []int {
	statMap := make(map[int]int)
	for item := range items {
		statMap[item]++
	}

	stats := make([]itemStat, 0, len(statMap))
	for k, v := range statMap {
		stats = append(stats, itemStat{key: k, val: v})
	}

	slices.SortFunc(stats, cmp)
	out := make([]int, 0, n)
	for k := range n {
		out = append(out, stats[k].key)
	}

	return out
}

func MultSlice(s []int) int {
	result := 1
	for _, n := range s {
		result *= n
	}
	return result
}
