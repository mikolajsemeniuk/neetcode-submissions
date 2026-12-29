func climbStairs(n int) int {
    if n <= 2 {
		return n
	}

	prev1, prev2 := 2, 1
	for i := 3; i <= n; i++ {
		sum := prev1 + prev2
		prev2, prev1 = prev1, sum
	}

	return prev1
}
