func findTargetSumWays(nums []int, target int) int {
    sum := 0
    for _, n := range nums {
        sum += n
    }

    if target > sum || target < -sum || (sum+target)%2 != 0 {
        return 0
    }

    s := (sum + target) / 2

    // dp[j] = liczba podzbiorów o sumie j
    dp := make([]int, s+1)
    dp[0] = 1

    for _, n := range nums {
        for j := s; j >= n; j-- {
            dp[j] += dp[j-n]
        }
    }
    return dp[s]
}