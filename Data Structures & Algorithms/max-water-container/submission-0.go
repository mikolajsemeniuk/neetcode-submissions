func maxArea(heights []int) int {
    left, right := 0, len(heights)-1
    
	var out int
    for left < right {
        // Height is set by lower bar.
        h := heights[left]
        if heights[right] < h {
            h = heights[right]
        }

        area := h * (right - left)
        out = max(out, area)

        // Set a marker on lower bar.
        if heights[left] < heights[right] {
            left++
        } else {
            right--
        }
    }

    return out
}