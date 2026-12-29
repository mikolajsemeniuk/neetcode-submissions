func validPalindrome(s string) bool {
	isPal := func(l, r int) bool {
		for l < r {
			if s[l] != s[r] {
				return false
			}

			l++
			r--
		}

		return true
	}

	l, r := 0, len(s) - 1
	for l < r {
		if s[l] != s[r] {
			return isPal(l + 1, r) || isPal(l, r - 1)
		}

		l++
		r--
	}

	return true
}
