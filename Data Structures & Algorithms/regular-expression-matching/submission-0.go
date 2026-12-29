func isMatch(s string, p string) bool {
    n, m := len(s), len(p)

    dp := make([][]bool, n+1)
    for i := range dp {
        dp[i] = make([]bool, m+1)
    }
    dp[0][0] = true

    for j := 2; j <= m; j++ {
        if p[j-1] == '*' {
            dp[0][j] = dp[0][j-2]
        }
    }

    for i := 1; i <= n; i++ {
        for j := 1; j <= m; j++ {
            if p[j-1] == '.' || p[j-1] == s[i-1] {
                dp[i][j] = dp[i-1][j-1]
				continue
            }

			if p[j-1] == '*' {
                dp[i][j] = dp[i][j-2]
                if p[j-2] == '.' || p[j-2] == s[i-1] {
                    dp[i][j] = dp[i][j] || dp[i-1][j]
                }
            } 
        }
    }

    return dp[n][m]
}