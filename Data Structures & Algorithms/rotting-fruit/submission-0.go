func orangesRotting(grid [][]int) int {
    rows, cols := len(grid), len(grid[0])
    var queue [][2]int
    var fresh int

    for r := 0; r < rows; r++ {
        for c := 0; c < cols; c++ {
            switch grid[r][c] {
            case 2:
                queue = append(queue, [2]int{r, c})
            case 1:
                fresh++
            }
        }
    }

    dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
    minutes := 0

    for len(queue) > 0 && fresh > 0 {
        size := len(queue)
        for i := 0; i < size; i++ {
            cur := queue[i]
            for _, d := range dirs {
                nr, nc := cur[0]+d[0], cur[1]+d[1]
                if nr < 0 || nc < 0 || nr >= rows || nc >= cols || grid[nr][nc] != 1 {
                    continue
                }
				
                grid[nr][nc] = 2
                fresh--
                queue = append(queue, [2]int{nr, nc})
            }
        }
        queue = queue[size:]
        minutes++
    }

    if fresh > 0 {
        return -1
    }

    return minutes
}