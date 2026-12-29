func groupAnagrams(strs []string) [][]string {
    groups := make(map[[26]uint16][]string, len(strs))
    for _, v := range strs {
        var key [26]uint16
        for i := range v {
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