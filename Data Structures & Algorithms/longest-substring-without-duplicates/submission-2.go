func lengthOfLongestSubstring(s string) int {
	start, count := 0, 0
	seen := map[rune]int{}
	for i, c := range s {
		if v, ok := seen[c]; ok && v >= start {
			start = v + 1
		}

		seen[c] = i
		span := i - start + 1
		count = max(count, span)
	}

	return count
}
