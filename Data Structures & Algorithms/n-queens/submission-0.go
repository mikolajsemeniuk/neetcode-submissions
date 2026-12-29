func solveNQueens(n int) [][]string {
    var out [][]string
    cols := make([]bool, n)
    d1 := make([]bool, 2*n)
    d2 := make([]bool, 2*n)
    pos := make([]int, n)

    var place func(r int)
    place = func(r int) {
        if r == n {
            board := make([]string, n)
            for i, c := range pos {
                board[i] = strings.Repeat(".", c) + "Q" + strings.Repeat(".", n-c-1)
            }

            out = append(out, board)
            return
        }
		
        for c := 0; c < n; c++ {
            a, b := r+c, r-c+n
            if cols[c] || d1[a] || d2[b] {
                continue
            }

            cols[c], d1[a], d2[b] = true, true, true
            pos[r] = c
            place(r + 1)
            cols[c], d1[a], d2[b] = false, false, false
        }
    }

    place(0)

    return out
}