package algo

import "fmt"

func FillCollectionInt() {
	var collection []int
	element := 10
	for i := 0; i < 5000; i++ {
		collection = append(collection, element)
		fmt.Println(cap(collection))
	}
}

func FillSliceInt() {
	collection := make([]int, 0, 5000)
	element := 10
	for i := 0; i < 5000; i++ {
		collection = append(collection, element)
		fmt.Println(cap(collection))
	}
}

func Collect() [][]int {
	var res [][]int
	for i := 0; i < 3; i++ {
		buf := make([]int, 0, 2)
		buf = append(buf[:0], i, i*10)
		res = append(res, buf)
	}
	return res
}
