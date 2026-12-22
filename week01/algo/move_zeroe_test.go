package algo

import (
	"slices"
	"testing"
)

func TestMoveZeroes(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{name: "MoveZeroes", in: []int{0, 1, 0, 3, 12}, want: []int{1, 3, 12, 0, 0}},
		{name: "MoveZeroes leading zeroes", in: []int{0, 0, 4, 3, 2, 1}, want: []int{4, 3, 2, 1, 0, 0}},
		{name: "MoveZeroes ending zeroes", in: []int{4, 3, 2, 1, 0, 0}, want: []int{4, 3, 2, 1, 0, 0}},
		{name: "MoveZeroes without zero", in: []int{4, 3, 2, 1, 7, 8, 105}, want: []int{4, 3, 2, 1, 7, 8, 105}},
		{name: "MoveZeroes many zero", in: []int{0, 0, 0}, want: []int{0, 0, 0}},
		{name: "MoveZeroes negative", in: []int{0, -10, 0, -20, -30}, want: []int{-10, -20, -30, 0, 0}},
		{name: "MoveZeroes single element", in: []int{0}, want: []int{0}},
		{name: "MoveZeroes empty", in: []int{}, want: []int{}},
		{name: "MoveZeroes nil", in: nil, want: []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origIn := make([]int, len(tt.in))
			copy(origIn, tt.in)
			MoveZeroes(tt.in)
			if !slices.Equal(tt.in, tt.want) {
				t.Errorf("MoveZeroes(%v) = %v, want %v", origIn, tt.in, tt.want)
			}
		})
	}
}
