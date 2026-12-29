func maxAreaOfIsland(grid [][]int) int {
    rows, cols := len(grid), len(grid[0])
	var fn func(r, c int) int 
	fn = func(r, c int) int {
		if r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] == 0 {
			return 0
		}

		grid[r][c] = 0
		top := fn(r - 1, c)
		bottom := fn(r + 1, c)
		left := fn(r, c - 1)
		right := fn(r, c + 1)

		return 1 + top + bottom + left + right
	}

	var out int
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == 1 {
				out = max(out, fn(r, c))
			}
		}
	}

	return out
}
