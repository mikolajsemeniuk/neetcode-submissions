func removeDuplicates(nums []int) int {
	var out int
	for i := 1; i < len(nums); i++ {
		if nums[i-1] == nums[i] {
			out++
		}

		nums[i-out] = nums[i]
	}

	return len(nums) - out
}