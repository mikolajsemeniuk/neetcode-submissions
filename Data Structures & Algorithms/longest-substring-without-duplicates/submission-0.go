func lengthOfLongestSubstring(s string) int {
    start, count := 0, 0
    seen := map[rune]int{}

    for i, r := range s {
        if v, ok := seen[r]; ok && v >= start {
            start = v + 1
        }

        seen[r] = i
        current := i - start + 1
        count = max(count, current)
    }

    return count
}