func checkInclusion(s1 string, s2 string) bool {
    n, m := len(s1), len(s2)
    if n > m {
        return false
    }

    var need, window [26]int
    for i := 0; i < n; i++ {
        need[s1[i] - 'a']++
        window[s2[i] - 'a']++
    }

    if need == window {
        return true
    }

    for i := n; i < m; i++ {
        window[s2[i] - 'a']++
        window[s2[i - n] - 'a']--

        if need == window {
            return true
        }
    }

    return false
}
