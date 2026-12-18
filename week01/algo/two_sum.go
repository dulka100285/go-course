package algo

func TwoSum(nums []int, target int) []int {
	numMap := make(map[int]int, len(nums))
	for i := 0; i < len(nums); i++ {
		numMap[nums[i]] = target - nums[i]
	}

	for k, v := range numMap {
		_, ok := numMap[v]
		if ok {
			return []int{k, v}
		}
	}
	return nil
}
