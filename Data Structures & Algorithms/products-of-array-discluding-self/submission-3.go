func productExceptSelf(nums []int) []int {
	out := make([]int, len(nums))
	out[0] = 1
	for i := 1; i < len(nums); i++ {
		out[i] = out[i - 1] * nums[i - 1]
	}

	suffix := 1
	for i := len(out) - 1; i >= 0; i-- {
		out[i] *= suffix
		suffix *= nums[i]
	}

	return out
}
