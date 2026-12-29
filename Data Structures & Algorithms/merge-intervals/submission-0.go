func merge(intervals [][]int) [][]int {
    sort.Slice(intervals, func(i, j int) bool {
        return intervals[i][0] < intervals[j][0]
    })

    out := make([][]int, 0, len(intervals))
    actual := intervals[0]

    for i := 1; i < len(intervals); i++ {
        next := intervals[i]
        if next[0] <= actual[1] {
            actual[1] = max(actual[1], next[1])
        } else {
            out = append(out, actual)
            actual = next
        }
    }

    out = append(out, actual)

    return out
}