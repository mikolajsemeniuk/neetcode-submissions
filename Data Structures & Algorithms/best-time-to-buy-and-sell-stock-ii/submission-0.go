func maxProfit(prices []int) int {
    var out int
    for i := 1; i < len(prices); i++ {
        out += max(0, prices[i]-prices[i-1])
    }
	
    return out
}