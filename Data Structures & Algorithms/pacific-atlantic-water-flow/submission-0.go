func pacificAtlantic(heights [][]int) [][]int {
    rows := len(heights)
    cols := len(heights[0])

    pacific := make([][]bool, rows)
    atlantic := make([][]bool, rows)
    for i := range pacific {
        pacific[i] = make([]bool, cols)
        atlantic[i] = make([]bool, cols)
    }

    var pacificQueue [][2]int
    var atlanticQueue [][2]int

    for c := 0; c < cols; c++ {
        pacific[0][c] = true
        pacificQueue = append(pacificQueue, [2]int{0, c})

        atlantic[rows-1][c] = true
        atlanticQueue = append(atlanticQueue, [2]int{rows - 1, c})
    }

    for r := 0; r < rows; r++ {
        pacific[r][0] = true
        pacificQueue = append(pacificQueue, [2]int{r, 0})

        atlantic[r][cols-1] = true
        atlanticQueue = append(atlanticQueue, [2]int{r, cols - 1})
    }

    bfs(heights, pacificQueue, pacific)
    bfs(heights, atlanticQueue, atlantic)

    var out [][]int
    for r := 0; r < rows; r++ {
        for c := 0; c < cols; c++ {
            if pacific[r][c] && atlantic[r][c] {
                out = append(out, []int{r, c})
            }
        }
    }

    return out
}

func bfs(heights [][]int, queue [][2]int, visited [][]bool) {
    rows := len(heights)
    cols := len(heights[0])
    directions := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

    for len(queue) > 0 {
        cell := queue[0]
        queue = queue[1:]
        r, c := cell[0], cell[1]

        for _, d := range directions {
            nr, nc := r+d[0], c+d[1]
            if nr < 0 || nr >= rows || nc < 0 || nc >= cols {
                continue
            }
            
			if visited[nr][nc] {
                continue
            }
            
            if heights[nr][nc] < heights[r][c] {
                continue
            }

            visited[nr][nc] = true
            queue = append(queue, [2]int{nr, nc})
        }
    }
}
