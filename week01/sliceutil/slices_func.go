package sliceutil

// Reverse переворачивает исходную коллекцию
func Reverse(s []int) {
	for i := len(s) - 1; i > (len(s)-1)/2; i-- {
		s[len(s)-1-i], s[i] = s[i], s[len(s)-1-i]
	}
}

func RemoveAt(s []int, i int) []int {
	return append(s[:i], s[i+1:]...)
}

// Filter фильтрует входную коллекцию и отдает новую отфильтрованную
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
