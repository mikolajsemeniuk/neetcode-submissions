func minWindow(s string, t string) string {
    if len(s) < len(t) {
		return ""
	}

	var chars [128]int
	for _, c := range t {
		chars[c]++
	}

	left, required := 0, len(t)
	bestStart, bestLen := 0, len(s) + 1
	for right := 0; right < len(s); right++ {
		if chars[s[right]] > 0 {
			required--
		}

		chars[s[right]]--

		for required == 0 {
			if right - left + 1 < bestLen {
				bestLen = right - left + 1
				bestStart = left
			}

			chars[s[left]]++
			if chars[s[left]] > 0 {
				required++
			}

			left++
		}
	}

	if bestLen == len(s) + 1 {
		return ""
	}

	return s[bestStart: bestStart + bestLen]
}
