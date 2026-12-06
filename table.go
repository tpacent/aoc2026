package aoc2026

import "slices"

func NewTable[T comparable](w, h int) *Table[T] {
	return &Table[T]{
		w:    w,
		h:    h,
		data: make([]T, w*h),
	}
}

type Table[T comparable] struct {
	w, h int
	data []T
}

func (t *Table[T]) index(x, y int) int {
	return y*t.w + x
}

func (t *Table[T]) Get(x, y int) T {
	return t.data[t.index(x, y)]
}

func (t *Table[T]) Set(x, y int, item T) {
	t.data[t.index(x, y)] = item
}

func (t *Table[T]) Width() int {
	return t.w
}

func (t *Table[T]) Height() int {
	return t.h
}

func (t *Table[T]) Data() []T {
	return t.data
}

func (t *Table[T]) coords(index int) (x, y int) {
	return index % t.w, index / t.w
}

func (t *Table[T]) Find(value T) (x, y int) {
	index := slices.Index(t.data, value)
	if index < 0 {
		return -1, -1
	}
	return t.coords(index)
}
