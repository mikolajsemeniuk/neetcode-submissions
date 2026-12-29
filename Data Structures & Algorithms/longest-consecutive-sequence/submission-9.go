func longestConsecutive(nums []int) int {
	seen := map[int]struct{}{}
	for _, v := range nums {
		seen[v] = struct{}{}
	}

	var out int
	for k := range seen {
		if _, ok := seen[k - 1]; ok {
			continue
		}

		tmp := 1
		for {
			if _, ok := seen[k + tmp]; !ok {
				break
			}

			tmp++
		}
		
		out = max(out, tmp)
	}

	return out
}
