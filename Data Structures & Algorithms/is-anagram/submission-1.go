func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	var runes[26]uint
	for i := range len(s) {
		runes[s[i] - 'a']++
		runes[t[i] - 'a']--
	}

	for _, v := range runes {
		if v != 0 {
			return false
		}
	}

	return true
}
