func maximumProfit(profit []int, weight []int, capacity int) int {
    out := make([]int, capacity + 1)
    for i := range profit {
        for w := weight[i]; w <= capacity; w++ {
            out[w] = max(out[w], out[w - weight[i]] + profit[i])
        }
    }

    return out[capacity]
}