func coinChange(coins []int, amount int) int {
    out := make([]int, amount+1)
    for i := 1; i <= amount; i++ {
        out[i] = amount + 1
    }

    out[0] = 0
    for i := 1; i <= amount; i++ {
        for _, c := range coins {
            if c <= i && out[i-c]+1 < out[i] {
                out[i] = out[i-c] + 1
            }
        }
    }

    if out[amount] > amount {
        return -1
    }

    return out[amount]
}