package day2

import (
	"bufio"
	"cmp"
	"errors"
	"io"
	"iter"
)

var chardata = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

type Batch struct {
	char  byte
	count int
}

type BatchSeqWrap func(iter.Seq[Batch]) iter.Seq[Batch]

func WrapNoop(s iter.Seq[Batch]) iter.Seq[Batch] { return s }

func WalkDist(src iter.Seq[Batch], currChar byte) (total int) {
	curr := chardata[currChar]
	for item := range src {
		next := chardata[item.char]
		total += cmp.Or((next-curr+6)%6, 6) // transition
		total += 6*item.count - 6           // repeat steps
		curr = next
	}
	return
}

func ReadInput(src io.Reader) iter.Seq[Batch] {
	buf := bufio.NewReader(src)
	return func(yield func(Batch) bool) {
		for {
			c, err := buf.ReadByte()
			if err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				panic(err)
			}

			if !yield(Batch{char: c, count: 1}) {
				return
			}
		}
	}
}

func Rearrange(prg iter.Seq[Batch]) iter.Seq[Batch] {
	counts := make(map[byte]int)
	for batch := range prg {
		counts[batch.char] += batch.count
	}

	return func(yield func(Batch) bool) {
		for _, key := range []byte{'r', 'v', 'b', 'g', 'y', 'o'} {
			if counts[key] == 0 {
				continue
			}
			if !yield(Batch{char: key, count: counts[key]}) {
				return
			}
		}
	}
}
