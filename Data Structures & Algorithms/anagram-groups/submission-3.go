func groupAnagrams(strs []string) [][]string {
    idx := make(map[[26]uint8]int, len(strs))
    out := make([][]string, 0, len(strs))
    for _, s := range strs {
        var key [26]uint8
        for i := 0; i < len(s); i++ {
            key[s[i]-'a']++
        }
        if g, ok := idx[key]; ok {
            out[g] = append(out[g], s)
        } else {
            idx[key] = len(out)
            out = append(out, []string{s})
        }
    }
    return out
}