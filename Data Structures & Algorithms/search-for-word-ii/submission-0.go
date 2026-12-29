type TrieNode struct {
    children [26]*TrieNode
    word     string
}

func findWords(board [][]byte, words []string) []string {
    root := &TrieNode{}
    for _, w := range words {
        insert(root, w)
    }

    var out []string
    rows := len(board)
    cols := len(board[0])

    for r := 0; r < rows; r++ {
        for c := 0; c < cols; c++ {
            dfs(board, r, c, root, &out)
        }
    }

    return out
}

func insert(root *TrieNode, word string) {
    node := root
    for i := 0; i < len(word); i++ {
        idx := word[i] - 'a'
        if node.children[idx] == nil {
            node.children[idx] = &TrieNode{}
        }

        node = node.children[idx]
    }

    node.word = word
}

func dfs(board [][]byte, r, c int, node *TrieNode, result *[]string) {
    rows := len(board)
    cols := len(board[0])
    if r < 0 || r >= rows || c < 0 || c >= cols {
        return
    }

    ch := board[r][c]
    if ch == '#' {
        return
    }

    next := node.children[ch-'a']
    if next == nil {
        return
    }

    if next.word != "" {
        *result = append(*result, next.word)
        next.word = ""
    }

    board[r][c] = '#'

    dfs(board, r+1, c, next, result)
    dfs(board, r-1, c, next, result)
    dfs(board, r, c+1, next, result)
    dfs(board, r, c-1, next, result)

    board[r][c] = ch
}
