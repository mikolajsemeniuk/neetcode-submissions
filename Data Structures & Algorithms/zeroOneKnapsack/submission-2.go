func maximumProfit(profit []int, weight []int, capacity int) int {
	out := make([]int, capacity + 1)
	for i, w := range weight {
		for c := capacity; c >= w; c-- {
			prev := c - w
			best := out[prev] + profit[i]
			out[c] = max(out[c], best)
		} 
	}

	return out[capacity]
}
