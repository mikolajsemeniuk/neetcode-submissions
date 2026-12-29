func letterCombinations(digits string) []string {
    if len(digits) == 0 {
        return []string{}
    }

    keys := []string{"", "", "abc", "def", "ghi", "jkl", "mno", "pqrs", "tuv", "wxyz"}

    var out []string
    path := make([]byte, len(digits))

    var dfs func(i int)
    dfs = func(i int) {
        if i == len(digits) {
            out = append(out, string(path))
            return
        }
		
        for _, c := range []byte(keys[digits[i]-'0']) {
            path[i] = c
            dfs(i + 1)
        }
    }

    dfs(0)

    return out
}