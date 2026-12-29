func lengthOfLongestSubstring(s string) int {
	var start, span int
	seen := map[rune]int{}
	for i, v := range s {
		// zxyxz
		if j, ok := seen[v]; ok && j >= start {
			start = j + 1
		}

		seen[v] = i
		span = max(span, i + 1 - start)
	}

	return span
}
