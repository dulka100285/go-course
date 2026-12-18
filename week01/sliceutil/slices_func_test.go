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
			Reverse(tt.in)
			if !slices.Equal(tt.in, tt.want) {
				t.Errorf("ContainsDuplicate(%v) = %v, want %v", tt.in, tt.in, tt.want)
			}
		})
	}
}
