package main

import (
	"fmt"

	"github.com/dulka100285/go-course/week01/algo"
	"github.com/dulka100285/go-course/week01/java2go"
)

func main() {
	fmt.Println("Results of TwoSum method:")
	fmt.Println(algo.TwoSum([]int{2, 7, 11, 15}, 9))
	fmt.Println(algo.TwoSum([]int{3, 2, 4}, 6))
	fmt.Println(algo.TwoSum([]int{3, 3}, 6))
	fmt.Println(algo.TwoSum([]int{1, 5, 3}, 10))
	fmt.Println(algo.TwoSum([]int{3}, 6))

	fmt.Println()
	fmt.Println("Results of ContainsDuplicate method:")
	fmt.Println(algo.ContainsDuplicate([]int{1, 2, 3, 1}))
	fmt.Println(algo.ContainsDuplicate([]int{1, 2, 3, 4}))

	fmt.Println()
	fmt.Println("Results of Java2Go methods:")
	fmt.Println("Classify:")
	fmt.Println(java2go.Classify(20, "USA"))
	fmt.Println(java2go.Classify(19, "BY"))
	fmt.Println(java2go.Classify(9, "BY"))

	fmt.Println()
	fmt.Println("Repeat methods:")
	fmt.Println(java2go.Repeat("a", 3, " "))
	fmt.Println(java2go.Repeat("b", 4, ","))
	fmt.Println(java2go.RepeatWithoutSep("c", 3))
	fmt.Println(java2go.RepeatTwice("d"))

	fmt.Println()
	fmt.Println("SumAll:")
	fmt.Println(java2go.SumAll([]string{"1", "2", "3", "4", "5"}))
	fmt.Println(java2go.SumAll([]string{"1", "2", "3", "4", "5", "6"}))
	fmt.Println(java2go.SumAll([]string{"1", "2", "3", "4", "5", "r"}))

	fmt.Println()
	fmt.Println("Stats:")
	fmt.Println(java2go.Stats([]int64{1, 2, 3, 4, 5}))
	fmt.Println(java2go.Stats([]int64{51, 24, 3, 14, 5}))
	fmt.Println(java2go.Stats([]int64{}))

	fmt.Println()
	fmt.Println("ParseLevel:")
	fmt.Println(java2go.ParseLevel("debug"))
	fmt.Println(java2go.ParseLevel("InFo"))
	fmt.Println(java2go.ParseLevel("WARN"))
	fmt.Println(java2go.ParseLevel("RETWWG"))
}
