func partitionLabels(s string) []int {
    var last [26]int
    for i := 0; i < len(s); i++ {
        last[s[i]-'a'] = i
    }

    var out []int
    var start, end int
    for i := 0; i < len(s); i++ {
		end = max(end, last[s[i]-'a'])

        if i == end {
            out = append(out, end-start+1)
            start = i + 1
        }
    }

    return out
}