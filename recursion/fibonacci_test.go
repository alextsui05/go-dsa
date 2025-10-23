package recursion

import (
	"fmt"
	"testing"
)

func TestFibonacci(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{n: 5, want: 5},
		{n: 6, want: 8},
		{n: 7, want: 13},
		{n: 8, want: 21},
		{n: 9, want: 34},
		{n: 10, want: 55},
		{n: 11, want: 89},
		{n: 12, want: 144},
		{n: 13, want: 233},
		{n: 46, want: 1836311903},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d", tt.n), func(t *testing.T) {
			if got := fibonacci(tt.n); got != tt.want {
				t.Errorf("fibonacci(%d) = %v, want %v", tt.n, got, tt.want)
			}
		})
	}
}
