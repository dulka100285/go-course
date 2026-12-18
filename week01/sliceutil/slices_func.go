package sliceutil

import "fmt"

// Reverse переворачивает исходную коллекцию
func Reverse(s []int) {
	for i := len(s) - 1; i > (len(s)-1)/2; i-- {
		s[len(s)-1-i], s[i] = s[i], s[len(s)-1-i]
	}
}

// RemoveAt удаляет index-ый элемент из коллекции
func RemoveAt(s []int, i int) ([]int, error) {
	if i < 0 || i >= len(s) {
		return s, fmt.Errorf("bad request parameter index: %d", i)
	}
	return append(s[:i], s[i+1:]...), nil
}

// Filter фильтрует входную коллекцию по функции фильтрации
func Filter(s []int, keep func(int) bool) []int {
	out := s[:0]
	for _, value := range s {
		if keep(value) {
			out = append(out, value)
		}
	}
	clear(s[len(out):])
	return out
}

// Dedup удаляет дубликаты из колекции
func Dedup(s []int) ([]int, error) {
	out := make([]int, len(s))
	copy(out, s)
	for index, _ := range s {
		if index != len(s)-1 && s[index] == s[index+1] {
			rem, err := RemoveAt(out, index)
			if err != nil {
				return nil, fmt.Errorf("error remove duplicate: index - %d, error - %s", index, err.Error())
			}
			out = rem
		}

	}
	return out, nil
}
