func characterReplacement(s string, k int) int {
	start, maxFreq := 0, 0
	var chars [26]int
	for end := 0; end < len(s); end++ {
		chars[s[end] - 'A']++
		maxFreq = max(maxFreq, chars[s[end] - 'A'])
		
		if end - start + 1 - maxFreq > k {
			chars[s[start] - 'A']--
			start++
		}
	}

	return len(s) - start
}
