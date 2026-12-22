package prof

import "strings"

func Slow(n int) int {
	s := 0
	for i := 0; i < n; i++ {
		s += strings.Count(strings.Repeat("ab", 50), "b")
	}
	return s
}

func Fast(n int) int {
	s := 0
	for i := 0; i < n; i++ {
		s += i & 7
	}
	return s
}
