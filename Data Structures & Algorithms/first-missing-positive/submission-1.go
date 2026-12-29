func firstMissingPositive(nums []int) int {
	sort.Ints(nums)

	out := 1
	for _, v := range nums {
		if v < 0 {
			continue
		}

		if v == out {
			out++
			continue
		}
		
		if v > out {
			break
		}
	}

	return out
}