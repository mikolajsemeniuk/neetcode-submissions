func canJump(nums []int) bool {
    var reach int
	for i := range nums {
		if i > reach {
			return false
		}
		
        reach = max(reach, i+nums[i])
	}
    
	return true
}
