func maxProfit(prices []int) int {
	minPrice, maxGain := prices[0], 0
	for _, price := range prices {
		minPrice = min(minPrice, price)
		maxGain = max(maxGain, price - minPrice)
	}

	return maxGain
}
