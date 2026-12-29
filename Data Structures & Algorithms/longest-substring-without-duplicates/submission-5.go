func lengthOfLongestSubstring(s string) int {
	start, out := 0, 0
	seen := map[rune]int{}
	// z x y x z
	for i, r := range s {
		if j, ok := seen[r]; ok && j >= start {
			start = j + 1
		}

		seen[r] = i
		span := i - start + 1
		out = max(out, span)
	}

	return out
}
