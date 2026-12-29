func removeElement(nums []int, val int) int {
    var out int
    for _, v := range nums {
        if v != val {
            nums[out] = v
            out++
        }
    }

    return out
}
