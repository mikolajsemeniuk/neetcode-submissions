func majorityElement(nums []int) []int {
	seen := map[int]int{}
	for _, v := range nums {
		seen[v]++
	}

	var out []int
	for k, v := range seen {
		if v > len(nums)/3 {
			out = append(out, k)
		}
	}

	return out
}
