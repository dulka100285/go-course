package algo

import "github.com/dulka100285/go-course/week01/sliceutil"

func MoveZeroes(nums []int) {
	var zeroIndexes []int
	for i, num := range nums {
		if num == 0 {
			zeroIndexes = append(zeroIndexes, i)
		}
	}
	sliceutil.Reverse(zeroIndexes)
	for _, zeroIndex := range zeroIndexes {
		sliceutil.RemoveAt(nums, zeroIndex)
		nums[len(nums)-1] = 0
	}
}
