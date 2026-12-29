func majorityElement(nums []int) int {
    var count, out int
	for _, v := range nums {
		if count == 0 {
			out = v
			count++
			continue
		}

		if v == out {
			count++
			continue
		}

		count--
	}

	return out
}
