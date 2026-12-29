func threeSum(nums []int) [][]int {
	sort.Ints(nums)
	
	var out [][]int
	for left := 0; left < len(nums) - 2; left++ {
		// Omit duplicates.
		if left > 0 && nums[left] == nums[left - 1] {
			continue
		}

		// If the smallest element is greater than 0, 3 sum cannot be made.
		if nums[left] > 0 {
			break
		}

		mid, right := left + 1, len(nums) - 1
		for mid < right {
			sum := nums[left] + nums[mid] + nums[right]
			if sum < 0 {
				mid++
				continue
			}

			if sum > 0 {
				right--
				continue
			}

			out = append(out, []int{nums[left], nums[mid], nums[right]})
			mid++
			right--

			// Omit duplicates.
			for mid < right && nums[mid] == nums[mid - 1] {
				mid++
			}

			// Omit duplicates.
			for mid < right && nums[right] == nums[right + 1] {
				right--
			}
		}
	}

	return out
}
