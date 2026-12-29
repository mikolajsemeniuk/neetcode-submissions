func maxArea(heights []int) int {
	i, j := 0, len(heights) - 1
	var out int
	for i < j {
		area := min(heights[i], heights[j]) * (j - i)
		out = max(out, area)

		if heights[i] < heights[j] {
			i++
		} else {
			j--
		}
	}

	return out
}
