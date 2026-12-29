func characterReplacement(s string, k int) int {
    var count [26]int
    maxFreq := 0
    left := 0

    for right := 0; right < len(s); right++ {
        count[s[right]-'A']++
        maxFreq = max(maxFreq, count[s[right]-'A'])

        if (right-left+1) - maxFreq > k {
            count[s[left]-'A']--
            left++
        }
    }

    return len(s) - left
}