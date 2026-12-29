func isAlphaNumeric(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

func isPalindrome(s string) bool {
	left, right := 0, len(s) - 1
	for left < right {
		if !isAlphaNumeric(s[left]) {
			left++
			continue
		}

		if !isAlphaNumeric(s[right]) {
			right--
			continue
		}

		if unicode.ToLower(rune(s[left])) != unicode.ToLower(rune(s[right])) {
			return false
		}

		left++
		right--
	}

	return true
}
