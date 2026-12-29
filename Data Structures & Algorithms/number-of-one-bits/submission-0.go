func hammingWeight(n int) int {
    var out int
    for n != 0 {
        n &= n - 1
        out++
    }

    return out
}