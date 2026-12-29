type cell struct{r, c, d int}

func shortestPath(grid [][]int) int {
    rows, cols := len(grid), len(grid[0])
    
    // Start is a rock we cannot start from this cell.
	if grid[0][0] != 0 {
		return -1
	}

	// Meta is a rock we cannot reach there.
	if grid[rows - 1][cols - 1] != 0 {
		return -1
	}

	// 1x1 grid, start is equal meta.
	if rows == 1 && cols == 1 {
		return 0
	}

    // Mark as visited.
    grid[0][0] = 1

    moves := [4][2]int{ {-1, 0}, {1, 0}, {0, -1}, {0, 1} }
    head := 0
    queue := []cell{{0, 0, 0}}
    for head < len(queue) {
        from := queue[head]
        head++
        for _, m := range moves {
            r, c := from.r + m[0], from.c + m[1]
            if r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] == 1 {
                continue
            }

            if r == rows - 1 && c == cols - 1 {
                return from.d + 1
            }

            queue = append(queue, cell{r, c, from.d + 1})
            grid[r][c] = 1
        }
    }

    return -1
}
