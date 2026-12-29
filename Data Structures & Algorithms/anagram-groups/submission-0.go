func groupAnagrams(strs []string) [][]string {
	seen := map[string][]string{}
	for _, s := range strs {
		v := []rune(s)
    	sort.Slice(v, func(i int, j int) bool { return v[i] < v[j] })
		key := string(v)
		seen[key] = append(seen[key], s)
	}

	var out [][]string
	for _, v := range seen {
		out = append(out, v)
	}

	return out
}
