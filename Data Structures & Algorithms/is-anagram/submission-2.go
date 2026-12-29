func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	var chars [26]uint8
	for i := range s {
		chars[s[i] - 'a']++
		chars[t[i] - 'a']--
	}

	for i := range chars {
		if chars[i] != 0 {
			return false
		}
	}

	return true
}
