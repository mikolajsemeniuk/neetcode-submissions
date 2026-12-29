func uniquePaths(m int, n int) int {
    out := make([]int, n)
    for i := 0; i < n; i++ {
        out[i] = 1
    }

    for i := 1; i < m; i++ {
        for j := 1; j < n; j++ {
            out[j] += out[j-1]
        }
    }

    return out[n-1]
}