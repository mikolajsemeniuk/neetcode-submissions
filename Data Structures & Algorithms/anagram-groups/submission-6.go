func groupAnagrams(strs []string) [][]string {
	groups := map[[26]uint8][]string{}
	for _, v := range strs {
		var key [26]uint8
		for i := 0; i < len(v); i++ {
			key[v[i] - 'a']++
		}

		groups[key] = append(groups[key], v)
	}

	out := make([][]string, 0, len(groups))
	for _, v := range groups {
		out = append(out, v)
	}

	return out
}
