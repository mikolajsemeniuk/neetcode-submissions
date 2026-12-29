func maxArea(heights []int) int {
	var out int
	i, j := 0, len(heights) - 1
	for i < j {
		h := min(heights[i], heights[j])
		area := h * (j - i)
		out = max(out, area)

		if heights[i] < heights[j] {
			i++
		} else {
			j--
		}
	}

	return out
}
