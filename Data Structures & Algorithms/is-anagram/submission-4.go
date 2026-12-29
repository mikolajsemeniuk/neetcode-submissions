func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	var chars [26]uint
	for i := 0; i < len(s); i++ {
		chars[s[i] - 'a']++
		chars[t[i] - 'a']--
	}

	for i := range 26 {
		if chars[i] != 0 {
			return false
		}
	}

	return true
}
