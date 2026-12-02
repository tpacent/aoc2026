package day2

import "bytes"

var chardata = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func Distance(prg []byte) (total int) {
	var curr int

	for _, char := range prg {
		next := chardata[char]
		if next > curr {
			total += next - curr
		} else {
			total += 6 - (curr - next)
		}
		curr = next
	}

	return
}

func Rearrange(prg []byte) (out []byte) {
	seq := []byte{'r', 'v', 'b', 'g', 'y', 'o'}
	counts := make(map[byte]int)
	for _, c := range prg {
		counts[c]++
	}
	for _, key := range seq {
		out = append(out, bytes.Repeat([]byte{key}, counts[key])...)
	}
	return
}
