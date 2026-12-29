func searchMatrix(matrix [][]int, target int) bool {
    row, col := 0, len(matrix[0]) - 1
    for row < len(matrix) && col >= 0 {
        v := matrix[row][col]
        switch {
        case v == target:
            return true
        case v > target:
            col--
        default:
            row++
        }
    }

    return false
}
