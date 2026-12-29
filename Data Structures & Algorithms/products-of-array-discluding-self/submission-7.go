func productExceptSelf(nums []int) []int {
	n := len(nums)
	out := make([]int, n)
	
	//           left   right
	// out[0]   1 · b · c · d
	// out[1]   a · 1 · c · d
	// out[2]   a · b · 1 · d
	// out[3]   a · b · c · 1
	prefix := 1
	for i := 0; i < n; i++ {
		out[i] = prefix
		prefix *= nums[i]
	}

	suffix := 1
	for i := n - 1; i >= 0; i-- {
		out[i] *= suffix
		suffix *= nums[i]
	}

	return out
}
