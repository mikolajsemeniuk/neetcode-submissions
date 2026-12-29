func subarraySum(nums []int, k int) int {
	seen := map[int]int{0: 1}
	var sum, out int
	for _, n := range nums {
		sum += n
		out += seen[sum-k]
		seen[sum]++
	}

	return out
}