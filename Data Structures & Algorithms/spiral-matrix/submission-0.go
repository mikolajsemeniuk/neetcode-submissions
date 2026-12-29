func spiralOrder(matrix [][]int) []int {
    if len(matrix) == 0 || len(matrix[0]) == 0 {
        return nil
    }

    var out []int
    top, bottom := 0, len(matrix)-1
    left, right := 0, len(matrix[0])-1

	// [1 2 3] -> 0
	// [4 5 6] -> 1
	// [7 8 9] -> 2
    for top <= bottom && left <= right {
        for i := left; i <= right; i++ {
			out = append(out, matrix[top][i])
		}
		top++

		for i := top; i <= bottom; i++ {
			out = append(out, matrix[i][right])
		}
		right--

		if top <= bottom {
			for i := right; i >= left; i-- {
				out = append(out, matrix[bottom][i])
			}
			bottom--
		}

		if left <= right {
			for i := bottom; i >= top; i-- {
				out = append(out, matrix[i][left])
			}
			left++
		}
    }

    return out
}