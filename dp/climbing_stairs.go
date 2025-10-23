package dp

func minCostClimbingStairs(cost []int) int {
	n := len(cost)
	if n == 1 {
		return cost[0]
	}
	costFromSecond := cost[n-1]
	costFromFirst := cost[n-2]
	for i := n - 3; i >= 0; i-- {
		cost_i := cost[i] + min(costFromFirst, costFromSecond)
		costFromFirst, costFromSecond = cost_i, costFromFirst
	}
	return min(costFromFirst, costFromSecond)
}

func minCostClimbingStairsRecursive(cost []int) int {
	var costToClimb func(i int) int
	costToClimb = func(i int) int {
		if i >= len(cost) {
			return 0
		}
		return cost[i] + min(costToClimb(i+1), costToClimb(i+2))
	}
	if len(cost) == 1 {
		return cost[0]
	}

	return min(costToClimb(0), costToClimb(1))
}

func min(args ...int) int {
	minVal := args[0]
	for _, arg := range args {
		if arg < minVal {
			minVal = arg
		}
	}
	return minVal
}
