func groupAnagrams(strs []string) [][]string {
	seen := make(map[[26]uint8][]string, len(strs))
	for _, s := range strs {
		var key [26]uint8
		for j := range s {
			key[s[j] - 'a']++
		}

		seen[key] = append(seen[key], s)
	}

	out :=  make([][]string, 0, len(seen))
	for _, v := range seen {
		out = append(out, v)
	}

	return out
}
