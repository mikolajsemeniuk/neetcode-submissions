func maxArea(heights []int) int {
	i, j := 0, len(heights) - 1
	var out int
	for i < j {
		height := min(heights[i], heights[j])
		size := j - i
		area := height * size
		out = max(out, area)
		if heights[i] < heights[j] {
			i++
		} else {
			j--
		}
	}

	return out
}
