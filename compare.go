package simhash

import "math/bits"

func Hamming64(a, b uint64) int {
	return bits.OnesCount64(a ^ b)
}

func Similarity64(a, b uint64) float64 {
	return 1 - float64(Hamming64(a, b))/64.0
}
