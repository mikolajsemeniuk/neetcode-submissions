func isValid(s string) bool {
    m := map[rune]rune{
		'}': '{',
		')': '(',
		']': '[',
	}

	var stack []rune
	for _, r := range s {
		v, ok := m[r]
		if !ok {
			stack = append(stack, r)
			continue
		}

		if len(stack) == 0 {
            return false
        }

		last := stack[len(stack) - 1]
		if last != v {
			return false
		}

		stack = stack[:len(stack) - 1]
	}

	return len(stack) == 0
}
