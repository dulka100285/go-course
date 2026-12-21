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
		{name: "Reverse third", in: []int{4, 3, 2, 1, 7, 8, 15}, want: []int{15, 8, 7, 1, 2, 3, 4}},
		{name: "Reverse fourth", in: []int{4}, want: []int{4}},
		{name: "Reverse empty", in: []int{}, want: []int{}},
		{name: "Reverse nil", in: nil, want: []int{}},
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
		{name: "Filter even", in: []int{1, 2, 3, 4}, keep: func(v int) bool { return v%2 == 0 }, want: []int{2, 4}},
		{name: "Filter odd", in: []int{1, 2, 3, 4, 5, 53, 64, 82}, keep: func(v int) bool { return v%2 != 0 }, want: []int{1, 3, 5, 53}},
		{name: "Filter empty", in: []int{}, keep: func(v int) bool { return v%2 != 0 }, want: []int{}},
		{name: "Filter nil", in: nil, keep: func(v int) bool { return v%2 != 0 }, want: []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origIn := make([]int, len(tt.in))
			copy(origIn, tt.in)
			filteredCollection := Filter(tt.in, tt.keep)
			if !slices.Equal(filteredCollection, tt.want) {
				t.Errorf("Filter(%v) = %v, want %v", origIn, filteredCollection, tt.want)
			}
		})
	}
}

func TestRemoveAt(t *testing.T) {
	tests := []struct {
		name       string
		in         []int
		index      int
		errorExist bool
		want       []int
	}{
		{name: "RemoveAt index=2", in: []int{1, 2, 3, 4}, index: 2, errorExist: false, want: []int{1, 2, 4}},
		{name: "RemoveAt index=3", in: []int{1, 2, 3, 4}, index: 3, errorExist: false, want: []int{1, 2, 3}},
		{name: "RemoveAt index=-1", in: []int{1, 2, 3, 4}, index: -1, errorExist: true, want: []int{1, 2, 3, 4}},
		{name: "RemoveAt index=6", in: []int{1, 2, 3, 4}, index: 6, errorExist: true, want: []int{1, 2, 3, 4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origIn := make([]int, len(tt.in))
			copy(origIn, tt.in)
			result, err := RemoveAt(tt.in, tt.index)
			if !slices.Equal(result, tt.want) && (!tt.errorExist || tt.errorExist && err != nil) {
				t.Errorf("RemoveAt(%v, %v) = %v, want %v", origIn, tt.index, tt.in, tt.want)
			}
		})
	}
}

func TestDedup(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{name: "Dedup positive", in: []int{1, 2, 3, 4, 4, 6, 6}, want: []int{1, 2, 3, 4, 6}},
		{name: "Dedup without duplicates", in: []int{1, 2, 3}, want: []int{1, 2, 3}},
		{name: "Dedup small collection", in: []int{1, 2}, want: []int{1, 2}},
		{name: "Dedup small duplicates", in: []int{1, 1, 2}, want: []int{1, 2}},
		{name: "Dedup three duplicates", in: []int{1, 2, 2, 2, 3}, want: []int{1, 2, 3}},
		{name: "Dedup double duplicates", in: []int{1, 1, 2, 2, 2, 3}, want: []int{1, 2, 3}},
		{name: "Dedup minus", in: []int{-3, -3, 0, 0, 7}, want: []int{-3, 0, 7}},
		{name: "Dedup only duplicates", in: []int{5, 5, 5}, want: []int{5}},
		{name: "Dedup one element", in: []int{5}, want: []int{5}},
		{name: "Dedup empty", in: []int{}, want: []int{}},
		{name: "Dedup nil", in: nil, want: []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origIn := make([]int, len(tt.in))
			copy(origIn, tt.in)
			result := Dedup(tt.in)
			if !slices.Equal(result, tt.want) {
				t.Errorf("Dedup(%v) = %v, want %v", origIn, result, tt.want)
			}
		})
	}
}

func TestRotate(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		k    int
		want []int
	}{
		{name: "Rotate k=0", in: []int{1, 2, 3, 4, 5}, k: 0, want: []int{1, 2, 3, 4, 5}},
		{name: "Rotate k=1", in: []int{1, 2, 3, 4, 5}, k: 1, want: []int{5, 1, 2, 3, 4}},
		{name: "Rotate k=2", in: []int{1, 2, 3, 4, 5}, k: 2, want: []int{4, 5, 1, 2, 3}},
		{name: "Rotate k=5", in: []int{1, 2, 3, 4, 5}, k: 5, want: []int{1, 2, 3, 4, 5}},
		{name: "Rotate k=7", in: []int{1, 2, 3, 4, 5}, k: 7, want: []int{4, 5, 1, 2, 3}},
		{name: "Rotate k=-1", in: []int{1, 2, 3, 4, 5}, k: -1, want: []int{2, 3, 4, 5, 1}},
		{name: "Rotate k=-2", in: []int{1, 2, 3, 4, 5}, k: -2, want: []int{3, 4, 5, 1, 2}},
		{name: "Rotate k=-3", in: []int{1, 2, 3, 4, 5}, k: -3, want: []int{4, 5, 1, 2, 3}},
		{name: "Rotate k=-5", in: []int{1, 2, 3, 4, 5}, k: -5, want: []int{1, 2, 3, 4, 5}},
		{name: "Rotate k=-7", in: []int{1, 2, 3, 4, 5}, k: -7, want: []int{3, 4, 5, 1, 2}},
		{name: "Rotate single element positive", in: []int{1}, k: 18, want: []int{1}},
		{name: "Rotate single element negative", in: []int{1}, k: -17, want: []int{1}},
		{name: "Rotate empty", in: []int{}, k: 2, want: []int{}},
		{name: "Rotate nil", in: nil, k: 2, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origIn := make([]int, len(tt.in))
			copy(origIn, tt.in)
			Rotate(tt.in, tt.k)
			if !slices.Equal(tt.in, tt.want) {
				t.Errorf("Rotate(%v) = %v, want %v", origIn, tt.in, tt.want)
			}
		})
	}
}

func TestChunk(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		n    int
		want [][]int
	}{
		{name: "Rotate n=1", in: []int{1, 2, 3, 4, 5, 6, 7}, n: 1, want: [][]int{{1}, {2}, {3}, {4}, {5}, {6}, {7}}},
		{name: "Rotate n=2", in: []int{1, 2, 3, 4, 5, 6, 7}, n: 2, want: [][]int{{1, 2}, {3, 4}, {5, 6}, {7}}},
		{name: "Rotate n=3", in: []int{1, 2, 3, 4, 5, 6, 7}, n: 3, want: [][]int{{1, 2, 3}, {4, 5, 6}, {7}}},
		{name: "Rotate n=7", in: []int{1, 2, 3, 4, 5, 6, 7}, n: 7, want: [][]int{{1, 2, 3, 4, 5, 6, 7}}},
		{name: "Rotate n=10", in: []int{1, 2, 3, 4, 5, 6, 7}, n: 10, want: [][]int{{1, 2, 3, 4, 5, 6, 7}}},
		{name: "Rotate single element", in: []int{1}, n: 18, want: [][]int{{1}}},
		{name: "Rotate empty", in: []int{}, n: 2, want: [][]int{}},
		{name: "Rotate nil", in: nil, n: 2, want: nil},
		{name: "Rotate negative n", in: []int{1, 2, 3, 4, 5, 6, 7}, n: -1, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origIn := make([]int, len(tt.in))
			copy(origIn, tt.in)
			chunked := Chunk(tt.in, tt.n)
			if !slices.EqualFunc(chunked, tt.want, slices.Equal) {
				t.Errorf("Chunk(%v) = %v, want %v", origIn, chunked, tt.want)
			}
		})
	}
}

func TestChunkAppend(t *testing.T) {
	s := []int{1, 2, 3, 4, 5, 6}
	chunks := Chunk(s, 2)
	chunks[0] = append(chunks[0], 100)
	if !slices.Equal(s, []int{1, 2, 3, 4, 5, 6}) {
		t.Errorf("Append after chunk destroyed initial collection: %v", s)
	}
}
