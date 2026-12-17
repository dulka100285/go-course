package algo

func TwoSum(nums []int, target int) []int {
	for i := 0; i < len(nums); i++ {
		for j := 0; j < len(nums); j++ {
			if i != j {
				if nums[i]+nums[j] == target {
					return []int{i, j}
				}
			}
		}
	}
	return nil
}
