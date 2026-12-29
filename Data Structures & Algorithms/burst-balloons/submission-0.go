func maxCoins(nums []int) int {
    n := len(nums)
    arr := make([]int, n+2)
    arr[0], arr[n+1] = 1, 1
    copy(arr[1:], nums)

    m := n + 2
    dp := make([][]int, m)
    for i := range dp {
        dp[i] = make([]int, m)
    }

    for length := 2; length < m; length++ {
        for l := 0; l+length < m; l++ {
            r := l + length
            for k := l + 1; k < r; k++ {
                c := dp[l][k] + dp[k][r] + arr[l]*arr[k]*arr[r]
                if c > dp[l][r] {
                    dp[l][r] = c
                }
            }
        }
    }
	
    return dp[0][m-1]
}