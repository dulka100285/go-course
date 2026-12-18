package algo

import (
	"testing"
)

func TestContainsDuplicate(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want bool
	}{
		{name: "Exist duplicate", in: []int{1, 2, 3, 1}, want: true},
		{name: "Does not exist duplicate", in: []int{1, 2, 3, 4}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ContainsDuplicate(tt.in)
			if got != tt.want {
				t.Errorf("ContainsDuplicate(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
