package sliceutil

import (
	"slices"
	"testing"
)

func TestReverse(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{name: "Reverse first", in: []int{1, 2, 3, 4}, want: []int{4, 3, 2, 1}},
		{name: "Reverse second", in: []int{4, 3, 2, 1}, want: []int{1, 2, 3, 4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origIn := make([]int, len(tt.in))
			copy(origIn, tt.in)
			Reverse(tt.in)
			if !slices.Equal(tt.in, tt.want) {
				t.Errorf("Reverse(%v) = %v, want %v", origIn, tt.in, tt.want)
			}
		})
	}
}

func TestFilter(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		keep func(int) bool
		want []int
	}{
		{name: "Filter odd", in: []int{1, 2, 3, 4}, keep: func(v int) bool { return v%2 == 0 }, want: []int{2, 4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origIn := make([]int, len(tt.in))
			copy(origIn, tt.in)
			filteredCollection := Filter(tt.in, tt.keep)
			if !slices.Equal(filteredCollection, tt.want) {
				t.Errorf("Filter(%v) = %v, want %v", tt.in, filteredCollection, tt.want)
			}
		})
	}
}
