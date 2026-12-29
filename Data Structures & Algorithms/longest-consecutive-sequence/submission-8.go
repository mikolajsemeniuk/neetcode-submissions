func longestConsecutive(nums []int) int {
	seen := map[int]struct{}{}
	for _, n := range nums {
		seen[n] = struct{}{}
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
