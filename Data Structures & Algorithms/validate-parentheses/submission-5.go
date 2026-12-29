func isValid(s string) bool {
    brackets := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}

	var stack []rune
	for _, v := range s {
		prev, ok := brackets[v]
		if !ok {
			stack = append(stack, v)
			continue
		}

		if len(stack) == 0 {
			return false
		}

		last := stack[len(stack) - 1]
		if last != prev {
			return false
		}

		stack = stack[:len(stack) - 1]
	}

	return len(stack) == 0
}
