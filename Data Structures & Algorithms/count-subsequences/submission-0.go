func numDistinct(s string, t string) int {
    n, m := len(s), len(t)
    if m > n {
        return 0
    }

    dp := make([]int, m+1)
    dp[0] = 1

    for i := 0; i < n; i++ {
        for j := m; j >= 1; j-- {
            if s[i] == t[j-1] {
                dp[j] += dp[j-1]
            }
        }
    }

    return dp[m]
}