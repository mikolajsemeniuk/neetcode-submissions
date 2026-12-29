func longestCommonPrefix(strs []string) string {
    if len(strs) == 0 {
        return ""
    }

    for i := range len(strs[0]) {
		for _, v := range strs[1:] {
			if i == len(v) || strs[0][i] != v[i] {
				return strs[0][:i]
			}
		}
	}

    return strs[0]
}