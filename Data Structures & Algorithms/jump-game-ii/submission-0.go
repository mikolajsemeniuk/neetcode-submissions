func jump(nums []int) int {
    var out, end, longest int
    for i := 0; i < len(nums)-1; i++ {
		longest = max(longest, i+nums[i])
        if i != end {
			continue
        }

		out++
		end = longest
		if end >= len(nums)-1 {
			break
		}
    }

    return out
}