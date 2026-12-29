func minWindow(s string, t string) string {
    if len(s) < len(t) {
		return ""
	}

	var chars [128]int
	for _, v := range t {
		chars[v]++
	}

	var start, bestStart int
	required, bestSpan := len(t), len(s) + 1
	for i, v := range s {
		if chars[v] > 0 {
			required--
		}

		chars[v]--
		for required == 0 {
			span := i + 1 - start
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

	if bestSpan == len(s) + 1 {
		return ""
	}

	return s[bestStart:bestStart + bestSpan]
}
