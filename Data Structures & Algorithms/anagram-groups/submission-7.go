func groupAnagrams(strs []string) [][]string {
	groups := map[[26]uint][]string{}
	for _, v := range strs {
		var key [26]uint
		for _, c := range v {
			key[c - 'a']++
		}

		groups[key] = append(groups[key], v)
	}

	var out [][]string
	for _, v := range groups {
		out = append(out, v)
	}

	return out
}
