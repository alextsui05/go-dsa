package recursion

import "testing"

func TestFactorial(t *testing.T) {
	if got := factorial(5); got != 120 {
		t.Errorf("factorial() = %v, want 120", got)
	}
}
