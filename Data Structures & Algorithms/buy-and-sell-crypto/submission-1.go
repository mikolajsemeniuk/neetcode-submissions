func maxProfit(prices []int) int {
	minPrice, maxGain := prices[0], 0
	for _, v := range prices {
		minPrice = min(minPrice, v)
		maxGain = max(maxGain, v - minPrice)
	}

	return maxGain
}
