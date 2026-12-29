func maxSubArray(nums []int) int {
    tmp := nums[0]
    out := nums[0]
    for i := 1; i < len(nums); i++ {
        val := nums[i]
        tmp = max(tmp + val, val)
        out = max(out, tmp)
    }

    return out
}