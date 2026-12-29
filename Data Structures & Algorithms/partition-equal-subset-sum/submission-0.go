func canPartition(nums []int) bool {
    var total int
    for _, n := range nums {
        total += n
    }

    if total%2 != 0 {
        return false
    }

    target := total / 2
    out := make([]bool, target+1)
    out[0] = true

    for _, n := range nums {
        for s := target; s >= n; s-- {
            if out[s-n] {
                out[s] = true
            }
        }
    }

    return out[target]
}