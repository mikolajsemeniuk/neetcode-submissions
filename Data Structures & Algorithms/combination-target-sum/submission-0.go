import "slices"

func combinationSum(nums []int, target int) [][]int {
	var out [][]int
	var actual []int

	sort.Ints(nums)

	var fn func(start int, left int)
	fn = func(start int, left int) {
		if left == 0 {
			out = append(out, slices.Clone(actual))
			return
		}

		for i := start; i < len(nums); i++ {
			if nums[i] > left {
				break
			}

			actual = append(actual, nums[i])
			fn(i, left-nums[i])
			actual = actual[:len(actual)-1]
		}
	}

	fn(0, target)
	return out
}