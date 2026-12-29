func characterReplacement(s string, k int) int {
	start, maxFreq := 0, 0
	var count [26]int
	for end := 0; end < len(s); end++ {
		count[s[end] - 'A']++
		maxFreq = max(maxFreq, count[s[end] - 'A'])

		n := (end - start + 1)
		if n - maxFreq > k {
			count[s[start] - 'A']--
			start++
		}
	}

	return len(s) - start
}
