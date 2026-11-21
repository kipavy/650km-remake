package game

import "math/rand"

type RNG interface {
	Intn(n int) int
	Float64() float64
}

// NewRNG returns a deterministic generator for the given seed.
func NewRNG(seed int64) RNG { return rand.New(rand.NewSource(seed)) }
