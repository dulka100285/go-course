package algo

import (
	"testing"
)

func TestBestTimeToTrade(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want int
	}{
		{name: "BestTimeToTrade profit 12", in: []int{0, 1, 0, 3, 12}, want: 12},
		{name: "BestTimeToTrade profit 6", in: []int{1, 2, 3, 2, 7, 6}, want: 6},
		{name: "BestTimeToTrade no profit", in: []int{7, 6, 5, 4, 3, 2}, want: 0},
		{name: "BestTimeToTrade profit 8", in: []int{2, 10, 1, 3}, want: 8},
		{name: "BestTimeToTrade profit 5", in: []int{3, 8, 1, 2}, want: 5},
		{name: "BestTimeToTrade single", in: []int{1}, want: 0},
		{name: "BestTimeToTrade empty", in: []int{}, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			profit := BestTimeToTrade(tt.in)
			if profit != tt.want {
				t.Errorf("BestTimeToTrade(%v) = %v, want %v", tt.in, profit, tt.want)
			}
		})
	}
}
