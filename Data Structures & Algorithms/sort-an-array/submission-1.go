func quicksort(nums []int, low, high int) {
	if low >= high {
		return
	}

	i := low
	for j := low; j < high; j++ {
		if nums[j] < nums[high] {
			nums[i], nums[j] = nums[j], nums[i]
			i++
		}
	}

	nums[i], nums[high] = nums[high], nums[i]
	quicksort(nums, low, i - 1)
	quicksort(nums, i + 1, high)
}

func sortArray(nums []int) []int {
	quicksort(nums, 0, len(nums) - 1)
    return nums
}
