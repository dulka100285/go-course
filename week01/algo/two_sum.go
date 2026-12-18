package algo

func TwoSum(nums []int, target int) []int {
	numMap := make(map[int]int, len(nums))
	indexMap := make(map[int]int, len(nums))
	for i := 0; i < len(nums); i++ {
		numMap[nums[i]] = i
		indexMap[i] = nums[i]
	}

	for index, k := range indexMap {
		nextValue := target - k
		nextIndex, exist := numMap[nextValue]
		if exist && nextIndex != index {
			return []int{index, nextIndex}
		}
	}
	return nil
}
