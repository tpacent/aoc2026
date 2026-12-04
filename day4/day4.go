package day4

import (
	"bytes"
	"slices"
)

func ShortestPattern(p []byte) int {
	for size := 1; size <= len(p); size++ {
		if matchSize(p, size) {
			return size
		}
	}

	panic("unreachable")
}

func matchSize(p []byte, size int) bool {
	template := bytes.Repeat([]byte{'?'}, size)
	for chunk := range slices.Chunk(p, size) {
		if !merge(template, chunk) {
			return false
		}
	}
	return true
}

func merge(lower, upper []byte) bool {
	for idx := range len(upper) {
		if upper[idx] == '?' || upper[idx] == lower[idx] {
			continue
		}
		if lower[idx] != '?' {
			return false
		}
		lower[idx] = upper[idx]
	}

	return true
}
