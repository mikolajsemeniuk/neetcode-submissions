func rob(nums []int) int {
    n := len(nums)
    if n == 0 {
        return 0
    }
    
	if n == 1 {
        return nums[0]
    }

    // Case 1: rob houses [0, n-2] (without last).
    // Case 2: rob houses [1, n-1] (without first).
    return max(robLinear(nums[:n-1]), robLinear(nums[1:]))
}

func robLinear(nums []int) int {
    prev, curr := 0, 0
    for _, v := range nums {
        prev, curr = curr, max(curr, prev+v)
    }
	
    return curr
}
