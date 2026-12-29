func characterReplacement(s string, k int) int {
	var chars [26]int
	var start, freq int
	for i, v := range s {
		chars[v - 'A']++
		freq = max(freq, chars[v - 'A'])
		span := i + 1 - start
		if span > freq + k {
			chars[s[start] - 'A']--
			start++
		}
	}

	return len(s) - start
}
