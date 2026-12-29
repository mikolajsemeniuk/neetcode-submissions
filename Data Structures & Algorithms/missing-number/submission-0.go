func missingNumber(nums []int) int {
	n := len(nums)
	expected := n * (n + 1) / 2
	var actual int
	for _, v := range nums {
		actual += v
	}

	return expected - actual
}