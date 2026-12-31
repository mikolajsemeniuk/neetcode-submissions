func rotate(nums []int, k int) {
	n := len(nums)
    if n == 0 {
        return
    }

    k %= n

	copy(nums, slices.Concat(nums[n-k:], nums[:n-k]))
}
