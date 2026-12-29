func foreignDictionary(words []string) string {
	edges := make(map[byte]map[byte]bool)
	degrees := make(map[byte]int)

	for _, w := range words {
		for i := 0; i < len(w); i++ {
			c := w[i]
			if _, ok := edges[c]; !ok {
				edges[c] = make(map[byte]bool)
				degrees[c] = 0
			}
		}
	}

	for i := 0; i < len(words)-1; i++ {
		w1, w2 := words[i], words[i+1]
		minLen := len(w1)
		if len(w2) < minLen {
			minLen = len(w2)
		}

		found := false
		for j := 0; j < minLen; j++ {
			c1, c2 := w1[j], w2[j]
			if c1 != c2 {
				if !edges[c1][c2] {
					edges[c1][c2] = true
					degrees[c2]++
				}

				found = true
				break
			}
		}

		if !found && len(w1) > len(w2) {
			return ""
		}
	}

	var queue []byte
	for i, v := range degrees {
		if v == 0 {
			queue = append(queue, i)
		}
	}

	var result []byte
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		result = append(result, c)

		for next := range edges[c] {
			degrees[next]--
			if degrees[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	if len(result) != len(degrees) {
		return ""
	}

	return string(result)
}