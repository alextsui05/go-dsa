package recursion

import (
	"slices"
)

var fib = slices.Repeat([]int{-1}, 47)

func fibonacci(n int) int {
	var rec func(int) int
	rec = func(n int) int {
		if n < 0 {
			return 0
		}
		if fib[n] > -1 {
			return fib[n]
		}
		if n < 2 {
			fib[n] = n
			return fib[n]
		}
		fib[n] = rec(n-1) + rec(n-2)
		return fib[n]
	}

	return rec(n)
}
