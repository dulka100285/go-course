package main

import (
	"fmt"

	"github.com/dulka100285/go-course/week01/algo"
)

func main() {
	fmt.Print(algo.TwoSum([]int{2, 7, 11, 15}, 9))
	fmt.Print(algo.TwoSum([]int{3, 2, 4}, 6))

	fmt.Print(algo.ContainsDuplicate([]int{1, 2, 3, 1}))
	fmt.Print(algo.ContainsDuplicate([]int{1, 2, 3, 4}))
}
