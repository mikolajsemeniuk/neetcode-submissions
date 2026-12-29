func characterReplacement(s string, k int) int {
	var chars [28]int
	start, freq := 0, 0
	for i, r := range s {
		chars[r - 'A']++
		freq = max(freq, chars[r - 'A'])
		span := i - start + 1
		if span - freq > k {
			chars[s[start] - 'A']--
			start++
		}
	}

	return len(s[start:])
}
