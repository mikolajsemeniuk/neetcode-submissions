func characterReplacement(s string, k int) int {
	maxFreq, i := 0, 0
	var chars [26]int
	for j := 0; j < len(s); j++ {
		chars[s[j] - 'A']++
		maxFreq = max(maxFreq, chars[s[j] - 'A'])
		span := j - i + 1
		if span - maxFreq > k {
			chars[s[i] - 'A']--
			i++
		}
	}

	return len(s[i:])
}
