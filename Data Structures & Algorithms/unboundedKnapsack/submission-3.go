func maximumProfit(profit []int, weight []int, capacity int) int {
	out := make([]int, capacity + 1)

	for i, gain := range profit {
		for w := weight[i]; w <= capacity; w++ {
			prev := w - weight[i]
			best := out[prev] + gain
			out[w] = max(out[w], best)
		}
	}

	return out[capacity]
}
