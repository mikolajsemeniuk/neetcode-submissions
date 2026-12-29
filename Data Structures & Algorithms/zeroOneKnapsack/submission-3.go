func maximumProfit(profit []int, weight []int, capacity int) int {
	out := make([]int, capacity + 1)
	for i, w := range weight {
		for c := capacity; c >= w; c-- {
			prev := c - w
			gain := profit[i]
			best := out[prev] + gain
			out[c] = max(out[c], best)
		}
	}

	return out[capacity]
}
