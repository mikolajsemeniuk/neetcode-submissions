func exist(board [][]byte, word string) bool {
    rows, cols := len(board), len(board[0])
    var dfs func(r, c, id int) bool
    dfs = func(r, c, id int) bool {
        if id == len(word) {
            return true
        }

        if r < 0 || r >= rows || c < 0 || c >= cols || board[r][c] != word[id] {
            return false
        }

        temp := board[r][c]
        board[r][c] = '#'

        found := dfs(r+1, c, id+1) ||
            dfs(r-1, c, id+1) ||
            dfs(r, c+1, id+1) ||
            dfs(r, c-1, id+1)

        board[r][c] = temp

        return found
    }

    for r := 0; r < rows; r++ {
        for c := 0; c < cols; c++ {
            if dfs(r, c, 0) {
                return true
            }
        }
    }

    return false
}