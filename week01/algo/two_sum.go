package algo

func TwoSum(nums []int, target int) []int {
	numMap := make(map[int]int, len(nums))
	for i, num := range nums {
		nextValue := target - num
		prevIndex, exist := numMap[nextValue]
		if exist {
			return []int{prevIndex, i}
		}

		numMap[num] = i
	}
	return nil
}
