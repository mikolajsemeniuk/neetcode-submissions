func singleNumber(nums []int) int {
    var out int
    for _, v := range nums {
        out ^= v
    }

    return out
}