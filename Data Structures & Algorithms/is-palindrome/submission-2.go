func isAlphaNumeric(b byte) bool {
	isLower := b >= 'a' && b <= 'z'
	isUpper := b >= 'A' && b <= 'Z'
	isDigit := b >= '0' && b <= '9'

	return isLower || isUpper || isDigit
}

func isPalindrome(s string) bool {
	i, j := 0, len(s) - 1
	for i < j {
		if !isAlphaNumeric(s[i]) {
			i++
			continue
		}

		if !isAlphaNumeric(s[j]) {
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
