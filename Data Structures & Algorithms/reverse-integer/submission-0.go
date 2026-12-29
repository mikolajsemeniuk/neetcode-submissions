func reverse(v int) int {
    var out int
    for v != 0 {
        out = out*10 + v%10
        v /= 10
        if out > math.MaxInt32 || out < math.MinInt32 {
            return 0
        }
    }

    return out
}