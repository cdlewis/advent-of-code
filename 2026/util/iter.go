package util

import (
	"iter"
)

type Tuple[L, R any] struct {
	Left  L
	Right R
}

func Collect2[L, R any](seq iter.Seq2[L, R]) []Tuple[L, R] {
	result := make([]Tuple[L, R], 0)
	for l, r := range seq {
		result = append(result, Tuple[L, R]{Left: l, Right: r})
	}
	return result
}
