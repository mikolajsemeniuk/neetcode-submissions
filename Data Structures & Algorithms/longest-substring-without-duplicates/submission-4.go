func lengthOfLongestSubstring(s string) int {
	start, count := 0, 0
	seen := map[rune]int{}
	for i, v := range s {
		if index, ok := seen[v]; ok && index >= start {
			start = index + 1
		}

		seen[v] = i
		span := i - start + 1
		count = max(count, span)
	}

	return count
}
