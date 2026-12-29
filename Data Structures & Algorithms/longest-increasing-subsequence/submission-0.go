func lengthOfLIS(nums []int) int {
    if len(nums) == 0 {
        return 0
    }
    
	var tails []int
    for _, num := range nums {
        lo, hi := 0, len(tails)
        for lo < hi {
            mid := (lo + hi) / 2
            if tails[mid] < num {
                lo = mid + 1
            } else {
                hi = mid
            }
        }

        if lo == len(tails) {
            tails = append(tails, num)
        } else {
            tails[lo] = num
        }
    }
	
    return len(tails)
}