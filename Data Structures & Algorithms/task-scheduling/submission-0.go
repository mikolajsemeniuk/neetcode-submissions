func leastInterval(tasks []byte, n int) int {
    var count [26]int
    for _, t := range tasks {
        count[t-'A']++
    }

    var maxCount, numMax int
    for _, c := range count {
        if c > maxCount {
            maxCount, numMax = c, 1
        } else if c == maxCount {
            numMax++
        }
    }

	blocks := maxCount - 1
	size := n + 1

    return max(blocks * size + numMax, len(tasks))
}