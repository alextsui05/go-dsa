package dp

import "testing"

func TestMinCostClimbingStairs(t *testing.T) {
	tests := []struct {
		name string
		cost []int
		want int
	}{
		{
			name: "example 1",
			cost: []int{10, 15, 20},
			want: 15,
		},
		{
			name: "example 2",
			cost: []int{1, 100, 1, 1, 1, 100, 1, 1, 100, 1},
			want: 6,
		},
		{
			name: "two steps",
			cost: []int{10, 15},
			want: 10,
		},
		{
			name: "single step",
			cost: []int{10},
			want: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := minCostClimbingStairs(tt.cost); got != tt.want {
				t.Errorf("minCostClimbingStairs() = %v, want %v", got, tt.want)
			}
			if got := minCostClimbingStairsRecursive(tt.cost); got != tt.want {
				t.Errorf("minCostClimbingStairsRecursive() = %v, want %v", got, tt.want)
			}
		})
	}
}
