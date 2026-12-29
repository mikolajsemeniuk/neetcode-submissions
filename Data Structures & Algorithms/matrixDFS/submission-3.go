func countPaths(grid [][]int) int {
    rows, cols := len(grid), len(grid[0])
    var out int 
    var dfs func(r, c int)
    dfs = func(r, c int) {
        if r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] == 1 {
            return
        }

        if r == rows - 1 && c == cols - 1 {
            out++
            return
        }

        grid[r][c] = 1
        dfs(r - 1, c)
        dfs(r + 1, c)
        dfs(r, c - 1)
        dfs(r, c + 1)
        grid[r][c] = 0
    }

    dfs(0, 0)
    return out
}
