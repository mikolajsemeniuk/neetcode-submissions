func characterReplacement(s string, k int) int {
	var chars [26]int
	start, maxFreq := 0, 0
	for end := 0; end < len(s); end++ {
		chars[s[end] - 'A']++
		maxFreq = max(maxFreq, chars[s[end] - 'A'])
		span := end - start + 1
		if span - maxFreq > k {
			chars[s[start] - 'A']--
			start++
		}
	}

	return len(s[start:])
}
