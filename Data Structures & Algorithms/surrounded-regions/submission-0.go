func solve(board [][]byte) {
    if len(board) == 0 || len(board[0]) == 0 {
        return
    }
    
	m, n := len(board), len(board[0])
    var mark func(r, c int)
    mark = func(r, c int) {
        if r < 0 || r >= m || c < 0 || c >= n || board[r][c] != 'O' {
            return
        }
		
        board[r][c] = '#'
        mark(r+1, c)
        mark(r-1, c)
        mark(r, c+1)
        mark(r, c-1)
    }

    // 1. Oznacz wszystkie 'O' osiągalne z brzegu
    for r := 0; r < m; r++ {
        mark(r, 0)
        mark(r, n-1)
    }
    for c := 0; c < n; c++ {
        mark(0, c)
        mark(m-1, c)
    }

    // 2. Reszta 'O' jest otoczona -> 'X'; '#' wraca na 'O'
    for r := 0; r < m; r++ {
        for c := 0; c < n; c++ {
            switch board[r][c] {
            case 'O':
                board[r][c] = 'X'
            case '#':
                board[r][c] = 'O'
            }
        }
    }
}