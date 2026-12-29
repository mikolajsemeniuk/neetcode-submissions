func countSubstrings(s string) int {
    var out int

    expand := func(left, right int) {
        for left >= 0 && right < len(s) && s[left] == s[right] {
            out++
            left--
            right++
        }
    }

    for i := 0; i < len(s); i++ {
        expand(i, i)
        expand(i, i+1)
    }

    return out
}