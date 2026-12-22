package algo

func MoveZeroes(nums []int) {
	out := nums[:0]
	for _, value := range nums {
		if value != 0 {
			out = append(out, value)
		}
	}
	clear(nums[len(out):])
}
