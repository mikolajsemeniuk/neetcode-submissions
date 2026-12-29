import "slices"

func combinationSum(nums []int, target int) [][]int {
	sort.Ints(nums)

	var out [][]int
	var tmp []int
	var fn func(n, left int)
	fn = func(n, left int) {
		if left == 0 {
			out = append(out, slices.Clone(tmp))
			return
		}

		for i := n; i < len(nums); i++ {
			if nums[i] > left {
				break
			}

			if i > n && nums[i] == nums[i - 1] {
				continue
			}

			tmp = append(tmp, nums[i])
			fn(i, left - nums[i])
			tmp = tmp[:len(tmp) - 1]
		}
	}

	fn(0, target)

	return out
}
