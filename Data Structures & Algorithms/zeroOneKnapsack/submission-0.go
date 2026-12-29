func maximumProfit(profit []int, weight []int, capacity int) int {
	out := make([]int, capacity + 1)
	for i := range profit {
		for c := capacity; c >= weight[i]; c-- {
			out[c] = max(out[c], out[c - weight[i]] + profit[i])
		}
	}

	return out[capacity]
}
