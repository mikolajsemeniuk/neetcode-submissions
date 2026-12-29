func isAlphanumeric(b byte) bool {
	lower := b >= 'a' && b <= 'z'
	upper := b >= 'A' && b <= 'Z'
	digit := b >= '0' && b <= '9'

	return lower || upper || digit
}

func isPalindrome(s string) bool {
	i, j := 0, len(s) - 1
	for i <= j {
		if !isAlphanumeric(s[i]) {
			i++
			continue
		}

		if !isAlphanumeric(s[j]) {
			j--
			continue
		}

		if unicode.ToLower(rune(s[i])) != unicode.ToLower(rune(s[j])) {
			return false
		}

		i++
		j--
	}

	return true
}
