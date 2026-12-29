func characterReplacement(s string, k int) int {
	var chars [26]int
	start, maxFreq := 0, 0
	for i := 0; i < len(s); i++ {
		chars[s[i] - 'A']++
		maxFreq = max(maxFreq, chars[s[i] - 'A'])
		span := i - start + 1
		if span - maxFreq > k {
			chars[s[start] - 'A']--
			start++
		}
	}

	return len(s[start:])
}
