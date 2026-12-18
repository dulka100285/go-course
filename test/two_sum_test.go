package test

import (
	"slices"
	"testing"

	"github.com/dulka100285/go-course/week01/algo"
)

func TestTwoSumSuccess(t *testing.T) {
	got := algo.TwoSum([]int{2, 7, 11, 15}, 9)
	want := []int{0, 1}

	if !slices.Equal(got, want) {
		t.Errorf("got: %v, want: %v", got, want)
	}
}

func TestTwoSumSuccessSecond(t *testing.T) {
	got := algo.TwoSum([]int{3, 2, 4}, 6)
	want := []int{1, 2}

	if !slices.Equal(got, want) {
		t.Errorf("got: %v, want: %v", got, want)
	}
}

func TestTwoSumSuccessThird(t *testing.T) {
	got := algo.TwoSum([]int{3, 3}, 6)
	want := []int{0, 1}

	if !slices.Equal(got, want) {
		t.Errorf("got: %v, want: %v", got, want)
	}
}

func TestTwoSumUnsuccess(t *testing.T) {
	got := algo.TwoSum([]int{1, 5, 3}, 10)
	var want []int

	if !slices.Equal(got, want) {
		t.Errorf("got: %v, want: %v", got, want)
	}
}

func TestTwoSumUnsuccessSecond(t *testing.T) {
	got := algo.TwoSum([]int{3}, 6)
	var want []int

	if !slices.Equal(got, want) {
		t.Errorf("got: %v, want: %v", got, want)
	}
}
