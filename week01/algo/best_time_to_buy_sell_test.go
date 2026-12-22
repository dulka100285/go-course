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
		{name: "BestTimeToTrade no profit", in: []int{0, 1, 0, 3, 12}, want: 12},
		{name: "BestTimeToTrade profit 5", in: []int{1, 2, 3, 2, 7, 6}, want: 6},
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
