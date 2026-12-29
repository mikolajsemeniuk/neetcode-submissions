func productExceptSelf(nums []int) []int {
	n := len(nums)
	out := make([]int, n)
	out[0] = 1

	for i := 1; i < n; i++ {
		out[i] = out[i - 1] * nums[i - 1]
	}

	suffix := 1
	for i := len(nums) - 1; i >= 0; i-- {
		out[i] *= suffix
		suffix *= nums[i] 
	}

	return out
}
