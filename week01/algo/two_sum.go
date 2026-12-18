package algo

import "slices"

func TwoSum(nums []int, target int) []int {
	numMap := make(map[int]int, len(nums))
	for i, num := range nums {
		numMap[num] = i
		nextValue := target - num
		_, exist := numMap[nextValue]
		nextIndex := slices.Index(nums, nextValue)
		if exist && nextIndex != i {
			return []int{i, nextIndex}
		}
	}
	return nil
}
