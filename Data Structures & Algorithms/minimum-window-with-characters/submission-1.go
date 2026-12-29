func minWindow(s string, t string) string {
    if len(s) < len(t) {
		return ""
	}

	var chars [128]int
	for _, v := range t {
		chars[v]++
	}

	i, required := 0, len(t)
	bestStart, bestLen := 0, len(s) + 1
	for j := 0; j < len(s); j++ {
		if chars[s[j]] > 0 {
			required--
		}

		chars[s[j]]--
		for required == 0 {
			if j - i + 1 < bestLen {
				bestLen = j - i + 1
				bestStart = i
			}

			chars[s[i]]++
			if chars[s[i]] > 0 {
				required++
			}

			i++
		}
	}

	if len(s) + 1 == bestLen {
		return ""
	}

	return s[bestStart:bestStart+bestLen]
}
