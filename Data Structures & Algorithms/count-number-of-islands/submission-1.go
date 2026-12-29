func numIslands(grid [][]byte) int {
    rows, cols := len(grid), len(grid[0])
	var out int
	var fn func(r, c int)
	fn = func(r, c int) {
		if r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] == '0' {
			return
		}

		grid[r][c] = '0'
		fn(r - 1, c)
		fn(r + 1, c)
		fn(r, c - 1)
		fn(r, c + 1)
	}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == '1' {
				fn(r, c)
				out++
			}
		}
	}

	return out
}
