func maxProfit(prices []int) int {
	minPrice, maxProfit := prices[0], 0
	for _, v := range prices {
		minPrice = min(minPrice, v)
		maxProfit = max(maxProfit, v - minPrice)
	}

	return maxProfit
}
