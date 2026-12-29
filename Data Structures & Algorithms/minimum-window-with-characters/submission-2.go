func minWindow(s string, t string) string {
    if len(s) < len(t) {
		return ""
	}

	var chars [128]int
	for _, r := range t {
		chars[r]++
	}

	start, required := 0, len(t)
	bestStart, bestLen := 0, len(s) + 1
	for end := 0; end < len(s); end++ {
		if chars[s[end]] > 0 {
			required--
		}

		chars[s[end]]--
		for required == 0 {
			span := end - start + 1
			if span < bestLen {
				bestLen = span
				bestStart = start
			}

			chars[s[start]]++
			if chars[s[start]] > 0 {
				required++
			}

			start++
		}
	}

	if bestLen == len(s) + 1 {
		return ""
	}

	return s[bestStart:bestStart+bestLen]
}
