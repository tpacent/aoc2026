package aoc2026

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"os"
	"path/filepath"
	"strconv"
)

func GetInputFile(day int) (*os.File, error) {
	dir, ok := os.LookupEnv(InputsEnvKey)
	if !ok {
		return nil, fmt.Errorf("must specify directory with inputs")
	}

	filename := filepath.Join(dir, fmt.Sprintf("day%d.txt", day))
	return os.Open(filename)
}

func NumberLines(r io.Reader) iter.Seq[int] {
	s := bufio.NewScanner(r)
	return func(yield func(int) bool) {
		for s.Scan() {
			n, err := strconv.Atoi(s.Text())
			if err != nil {
				panic(err)
			}
			if !yield(n) {
				break
			}
		}
		if err := s.Err(); err != nil {
			panic(err)
		}
	}
}
