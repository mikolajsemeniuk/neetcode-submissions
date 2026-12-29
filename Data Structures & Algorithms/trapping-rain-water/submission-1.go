func trap(height []int) int {
	low, high := 0, len(height) - 1
	var left, right, out int

	for low < high {
		if height[low] < height[high] {
			if height[low] >= left {
				left = height[low]
			} else {
				out += left - height[low]
			}
			low++
		} else {
			if height[high] >= right {
				right = height[high]
			} else {
				out += right - height[high]
			}
			high--
		}
	}

	return out
}
