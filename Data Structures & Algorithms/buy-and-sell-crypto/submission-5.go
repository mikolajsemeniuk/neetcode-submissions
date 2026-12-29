func maxProfit(prices []int) int {
	var out int
	lowest := prices[0]
	for _, v := range prices {
		lowest = min(lowest, v)
		out = max(out, v - lowest)
	}

	return out
}
