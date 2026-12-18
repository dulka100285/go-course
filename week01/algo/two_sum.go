package algo

import "slices"

func TwoSum(nums []int, target int) []int {
	numMap := make(map[int]int, len(nums))
	for i := 0; i < len(nums); i++ {
		numMap[nums[i]] = i
		nextValue := target - nums[i]
		_, exist := numMap[nextValue]
		nextIndex := slices.Index(nums, nextValue)
		if exist && nextIndex != i {
			return []int{i, nextIndex}
		}
	}
	return nil
}
