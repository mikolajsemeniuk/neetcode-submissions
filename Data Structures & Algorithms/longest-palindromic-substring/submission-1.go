func longestPalindrome(s string) string {
    n := len(s)
    if n < 1 {
        return ""
    }

    fn := func(s string, left, right int) int {
        for left >= 0 && right < n && s[left] == s[right] {
            left--
            right++
        }

        return right - left - 1
    }

    start, end := 0, 0
    for i := 0; i < n; i++ {
        len1 := fn(s, i, i)
        len2 := fn(s, i, i+1)

        best := len1
        best = max(best, len2)

        if best > end-start+1 {
            start = i - (best-1)/2
            end = i + best/2
        }
    }

    return s[start : end+1]
}