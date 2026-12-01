package aoc2026

import (
	"fmt"
	"os"
	"path/filepath"
)

func GetInputFile(day int) (*os.File, error) {
	dir, ok := os.LookupEnv(InputsEnvKey)
	if !ok {
		return nil, fmt.Errorf("must specify directory with inputs")
	}

	filename := filepath.Join(dir, fmt.Sprintf("day%d.txt", day))
	return os.Open(filename)
}
