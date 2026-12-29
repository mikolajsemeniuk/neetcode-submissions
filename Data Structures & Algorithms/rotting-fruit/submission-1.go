func orangesRotting(grid [][]int) int {
    rows, cols := len(grid), len(grid[0])
	
	var queue [][2]int
	var fresh int
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			switch grid[r][c] {
			case 1:
				fresh++
			case 2:
				queue = append(queue, [2]int{r, c})
			}
		}
	}

	moves := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	var minutes int
	for len(queue) > 0 && fresh > 0 {
		size := len(queue)
		for i := 0; i < size; i++ {
			item := queue[i]
			for _, m := range moves {
				r, c := item[0] + m[0], item[1] + m[1]
				if r < 0 || c < 0 || r >= rows || c >= cols || grid[r][c] != 1 {
                    continue
                }

				grid[r][c] = 2
				fresh--
				queue = append(queue, [2]int{r, c})
			}
		}

		minutes++
		queue = queue[size:]
	}

	if fresh > 0 {
        return -1
    }

    return minutes
}
