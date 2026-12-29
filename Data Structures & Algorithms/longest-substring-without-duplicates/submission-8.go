func lengthOfLongestSubstring(s string) int {
	var start, out int
	seen := map[rune]int{}
	for i, v := range s {
		if j, ok := seen[v]; ok && j >= start {
			start = j + 1
		}

		seen[v] = i
		span := i + 1 - start
		out = max(out, span)
	}

	return out
}
