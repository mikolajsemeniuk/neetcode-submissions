func maxProfit(prices []int) int {
    if len(prices) == 0 {
        return 0
    }
	
    hold := -prices[0]
    sold := 0
    rest := 0

    for _, p := range prices[1:] {
        prev := sold
        sold = hold + p
		hold = max(hold, rest-p)
		rest = max(rest, prev)
    }

    if sold > rest {
        return sold
    }

    return rest
}
