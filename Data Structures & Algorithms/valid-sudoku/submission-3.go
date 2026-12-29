func isValidSudoku(board [][]byte) bool {
	var rows, cols [9][9]bool
	var boxes [9][9][9]bool

	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			cell := board[i][j]
			if cell == '.' {
				continue
			}

			box := cell - '1'
			if rows[i][box] || cols[j][box] || boxes[i / 3][j / 3][box] {
				return false
			}

			rows[i][box] = true
			cols[j][box] = true
			boxes[i/3][j/3][box] = true
		}
	}

	return true
}
