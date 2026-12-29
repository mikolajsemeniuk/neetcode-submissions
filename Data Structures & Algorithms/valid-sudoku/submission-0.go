func isValidSudoku(board [][]byte) bool {
	var rows, cols [9][9]bool
	var boxes [3][3][9]bool

	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			c := board[i][j]
			if c == '.' {
				continue
			}
			n := c - '1'

			if rows[i][n] || cols[j][n] || boxes[i/3][j/3][n] {
				return false
			}

			rows[i][n] = true
			cols[j][n] = true
			boxes[i/3][j/3][n] = true
		}
	}
	
	return true
}