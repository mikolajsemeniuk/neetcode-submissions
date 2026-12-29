func minCostClimbingStairs(cost []int) int {
    prev, curr := 0, 0
    for i := 2; i <= len(cost); i++ {
        prev, curr = curr, min(curr+cost[i-1], prev+cost[i-2])
    }
	
    return curr
}