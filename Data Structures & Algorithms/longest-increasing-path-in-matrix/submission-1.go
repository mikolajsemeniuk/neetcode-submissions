func longestIncreasingPath(matrix [][]int) int {
    if len(matrix) == 0 || len(matrix[0]) == 0 {
        return 0
    }

    rows, cols := len(matrix), len(matrix[0])
    memo := make([][]int, rows)
    for i := range memo {
        memo[i] = make([]int, cols)
    }

    moves := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
    var dfs func(i, j int) int
    dfs = func(i, j int) int {
        if memo[i][j] != 0 {
            return memo[i][j]
        }

        out := 1
        for _, m := range moves {
            mi, mj := i+m[0], j+m[1]
            if mi < 0 || mi >= rows || mj < 0 || mj >= cols {
                continue
            }
            
            if matrix[mi][mj] <= matrix[i][j] {
                continue
            }

			out = max(out, 1 + dfs(mi, mj))
        }

        memo[i][j] = out
        return out
    }

    var out int
    for i := 0; i < rows; i++ {
        for j := 0; j < cols; j++ {
			out = max(out, dfs(i, j))
        }
    }

    return out
}