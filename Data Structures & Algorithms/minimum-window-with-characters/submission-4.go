func minWindow(s string, t string) string {
    if len(s) < len(t) {
		return ""
	}

	var chars [128]int
	for _, r := range t {
		chars[r]++
	}

	start, required := 0, len(t)
	bestStart, bestSpan := 0, len(s) + 1
	for i, r := range s {
		if chars[r] > 0 {
			required--
		}

		chars[r]--
		for required == 0 {
			span := i - start + 1
			if span < bestSpan {
				bestSpan = span
				bestStart = start
			}

			chars[s[start]]++
			if chars[s[start]] > 0 {
				required++
			}
			
			start++
		}
	}

	if len(s) + 1 == bestSpan {
		return ""
	}

	return s[bestStart:bestStart+bestSpan]
}
