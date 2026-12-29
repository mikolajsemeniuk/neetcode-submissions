func trap(height []int) int {
	left, right := 0, len(height) - 1
	var leftMax, rightMax, out int
	for left < right {
		if height[left] < height[right] {
			if height[left] >= leftMax {
				leftMax = height[left]
			} else {
				out += leftMax - height[left]
			}
			left++
		} else {
			if height[right] >= rightMax {
				rightMax = height[right]
			} else {
				out += rightMax - height[right]
			}
			right--
		}
	}

	return out
}
