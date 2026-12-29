func wordBreak(s string, wordDict []string) bool {
	set := map[string]bool{}
	for _, w := range wordDict {
		set[w] = true
	}

	n := len(s)
	out := make([]bool, n+1)
	out[0] = true

	for i := 1; i <= n; i++ {
		for j := 0; j < i; j++ {
			if out[j] && set[s[j:i]] {
				out[i] = true
				break
			}
		}
	}

	return out[n]
}