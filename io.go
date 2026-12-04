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

func inputPath(day int) (string, error) {
	dir, ok := os.LookupEnv(InputsEnvKey)
	if !ok {
		return "", fmt.Errorf("must specify directory with inputs")
	}
	return filepath.Join(dir, fmt.Sprintf("day%d.txt", day)), nil
}

func GetInputFile(day int) (*os.File, error) {
	filename, err := inputPath(day)
	if err != nil {
		return nil, err
	}
	return os.Open(filename)
}

func ReadInput(day int) ([]byte, error) {
	filename, err := inputPath(day)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filename)
}

func ReadSeqNumbers(r io.Reader) iter.Seq[int] {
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

func ReadSeqBytes(r io.Reader) iter.Seq[[]byte] {
	s := bufio.NewScanner(r)
	return func(yield func([]byte) bool) {
		for s.Scan() {
			if !yield(s.Bytes()) {
				break
			}
		}
		if err := s.Err(); err != nil {
			panic(err)
		}
	}
}
