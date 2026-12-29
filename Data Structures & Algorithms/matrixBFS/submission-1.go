func shortestPath(grid [][]int) int {
    rows, cols := len(grid), len(grid[0])
    
    if grid[0][0] != 0 || grid[rows-1][cols-1] != 0 {
        return -1
    }
    
    // przypadek brzegowy: 1x1 grid, start = meta
    if rows == 1 && cols == 1 {
        return 0
    }
    
    directions := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
    
    type cell struct{ r, c, dist int }
    queue := []cell{{0, 0, 0}}
    grid[0][0] = 1 // oznacz jako odwiedzone
    
    for len(queue) > 0 {
        curr := queue[0]
        queue = queue[1:]
        
        for _, d := range directions {
            r, c := curr.r+d[0], curr.c+d[1]
            
            if r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] != 0 {
                continue
            }
            
            if r == rows-1 && c == cols-1 {
                return curr.dist + 1
            }
            
            grid[r][c] = 1 // oznacz przed dodaniem do kolejki
            queue = append(queue, cell{r, c, curr.dist + 1})
        }
    }
    
    return -1
}