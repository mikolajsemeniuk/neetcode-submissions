type NumMatrix struct {
	data [][]int
}

func Constructor(matrix [][]int) NumMatrix {
	return NumMatrix{data: matrix}
}

func (m *NumMatrix) SumRegion(row1 int, col1 int, row2 int, col2 int) int {
	var out int
	for i := row1; i <= row2; i++ {
		for j := col1; j <= col2; j++ {
			out += m.data[i][j]
		}
	}

	return out
}

// Your NumMatrix object will be instantiated and called as such:
// obj := Constructor(matrix)
// param_1 := obj.SumRegion(row1,col1,row2,col2)
