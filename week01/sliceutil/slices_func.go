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

// Dedup удаляет дубликаты из отсортированной коллекции.
//
// Неотсортированная коллекция на входе вернет без ошибки неверный результат.
// Входящая коллекция меняется и становится невалидной.
func Dedup(s []int) []int {
	out := s[:0]
	for index := range s {
		if index == 0 || s[index] != s[index-1] {
			out = append(out, s[index])
		}
	}
	clear(s[len(out):])
	return out
}

// Rotate делает сдвиг коллекции вправо, если k>0, и влево - если k<0.
//
// Сдвиг циклический, выполняется на месте.
// Если k больше длины коллекции, то слайс сдвинется на остаток от деления k на длину коллекции.
// Если длина коллекции 5, а k=12, то остаток равен 2.
func Rotate(s []int, k int) {
	if len(s) == 0 {
		return
	}

	remainder := k % len(s)
	if remainder != 0 {
		Reverse(s)
		reverseIndex := remainder
		if remainder < 0 {
			reverseIndex = len(s) + remainder
		}
		Reverse(s[:reverseIndex])
		Reverse(s[reverseIndex:])
	}
}
