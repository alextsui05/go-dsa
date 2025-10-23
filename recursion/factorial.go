package recursion

func factorial(n int) int {
	res := 1
	var rec func(int)
	rec = func(n int) {
		if n <= 1 {
			return
		}
		res *= n
		rec(n - 1)
	}
	rec(n)
	return res
}
