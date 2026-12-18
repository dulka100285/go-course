package sliceutil

func Reverse(s []int) {
	for i := len(s) - 1; i > (len(s)-1)/2; i-- {
		lastElement := s[i]
		firstElement := s[len(s)-1-i]
		s[len(s)-1-i] = lastElement
		s[i] = firstElement
	}
}

func RemoveAt(s []int, i int) []int {
	return append(s[:i], s[i+1:]...)
}

func Filter(s []int, keep func(int) bool) []int {
	for i, value := range s {
		if keep(value) {
			s[i] = value
		}
	}
	return s
}
