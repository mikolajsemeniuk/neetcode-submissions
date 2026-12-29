func maxProfit(prices []int) int {
	best, lowest := 0, prices[0] 
	for _, v := range prices {
		lowest = min(lowest, v)
		best = max(best, v - lowest)
	}

	return best
}
