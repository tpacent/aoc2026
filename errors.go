package aoc2026

import "testing"

func ChkErr(t testing.TB, err error) {
	if err != nil {
		t.Fatal(err)
	}
}
