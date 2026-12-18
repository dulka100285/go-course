package algo

func ContainsDuplicate(nums []int) bool {
	numMap := make(map[int]int, len(nums))
	for i, value := range nums {
		_, exist := numMap[value]
		if exist {
			return true
		}
		numMap[value] = i
	}
	return false
}
