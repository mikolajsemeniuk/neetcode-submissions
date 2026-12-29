func mergeAlternately(word1 string, word2 string) string {
	n1 := len(word1)
	n2 := len(word2)
	n := max(n1, n2)
	
	var b strings.Builder
	for i := 0; i < n; i++ {
		if i < n1 {
			b.WriteRune(rune(word1[i]))
		}

		if i < n2 {
			b.WriteRune(rune(word2[i]))
		}
	}

	return b.String()
}
