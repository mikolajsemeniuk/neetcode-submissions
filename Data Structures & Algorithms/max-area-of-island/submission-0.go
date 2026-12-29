func maxAreaOfIsland(grid [][]int) int {
    var fn func(r, c int) int
    fn = func(r, c int) int {
        if r < 0 || c < 0 || r >= len(grid) || c >= len(grid[0]) || grid[r][c] == 0 {
            return 0
        }

        grid[r][c] = 0

        return 1 + fn(r+1, c) + fn(r-1, c) + fn(r, c+1) + fn(r, c-1)
    }

    var out int
    for r := range grid {
        for c := range grid[r] {
            out = max(out, fn(r, c))
        }
    }

    return out
}