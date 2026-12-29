func islandsAndTreasure(grid [][]int) {
    inf := 2147483647
    if len(grid) == 0 {
        return
    }

    rows, cols := len(grid), len(grid[0])
    var queue [][2]int
    for r := 0; r < rows; r++ {
        for c := 0; c < cols; c++ {
            if grid[r][c] == 0 {
                queue = append(queue, [2]int{r, c})
            }
        }
    }

    moves := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
    for len(queue) > 0 {
        cur := queue[0]
        queue = queue[1:]
        for _, m := range moves {
            r, c := cur[0]+m[0], cur[1]+m[1]
            if r < 0 || c < 0 || r >= rows || c >= cols || grid[r][c] != inf {
                continue
            }

            grid[r][c] = grid[cur[0]][cur[1]] + 1
            queue = append(queue, [2]int{r, c})
        }
    }
}