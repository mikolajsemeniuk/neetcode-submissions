func canJump(nums []int) bool {
    reach, target := 0, len(nums) - 1
    for i := 0; i <= reach; i++ {
        reach = max(reach, nums[i] + i)
        if reach >= target {
            return true
        }
    }

    return false
}
