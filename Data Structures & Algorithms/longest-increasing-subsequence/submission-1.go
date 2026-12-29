func lengthOfLIS(nums []int) int {
    if len(nums) == 0 {
        return 0
    }
    
	var out []int
    for _, num := range nums {
        lo, hi := 0, len(out)
        for lo < hi {
            mid := (lo + hi) / 2
            if out[mid] < num {
                lo = mid + 1
            } else {
                hi = mid
            }
        }
		
        if lo == len(out) {
            out = append(out, num)
        } else {
            out[lo] = num
        }
    }

    return len(out)
}