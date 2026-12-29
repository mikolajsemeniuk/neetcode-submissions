func groupAnagrams(strs []string) [][]string {
	seen := make(map[[26]uint8][]string, len(strs))
	for _, v := range strs {
		var key [26]uint8
		for i := range v {
			key[v[i] - 'a']++
		}

		seen[key] = append(seen[key], v)
	}
	
	out := make([][]string, 0, len(seen))
	for _, v := range seen {
		out = append(out, v)
	}

	return out
}
