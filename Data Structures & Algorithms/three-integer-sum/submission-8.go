func threeSum(nums []int) [][]int {
	sort.Ints(nums)
	var out [][]int
	for low := 0; low < len(nums) - 2; low++ {
		if nums[low] > 0 {
			break
		}

		if low > 0 && nums[low - 1] == nums[low] {
			continue
		}

		mid, high := low + 1, len(nums) - 1
		for mid < high {
			sum := nums[low] + nums[mid] + nums[high]
			if sum < 0 {
				mid++
				continue
			}

			if sum > 0 {
				high--
				continue
			}

			out = append(out, []int{ nums[low], nums[mid], nums[high] })
			mid++
			high--

			for mid < high && nums[mid] == nums[mid - 1] {
				mid++
			}

			for mid < high && nums[high] == nums[high + 1] {
				high--
			}
		}
	}

	return out
}
