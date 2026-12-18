package slices

func Reverse(s []int) []int {
	var reversed []int
	for i := len(s) - 1; i >= 0; i-- {
		reversed = append(reversed, s[i])
	}
	return reversed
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
