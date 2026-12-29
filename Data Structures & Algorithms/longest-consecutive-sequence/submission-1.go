func longestConsecutive(nums []int) int {
	seen := make(map[int]struct{}, len(nums))
	for _, v := range nums {
		seen[v] = struct{}{}
	}

	var out int
	for k := range seen {
		if _, ok := seen[k - 1]; ok {
			continue
		}

		count := 1
		for {
			if _, ok := seen[k + count]; !ok {
				break
			}

			count++
		}

		out = max(out, count)
	}

	return out
}
