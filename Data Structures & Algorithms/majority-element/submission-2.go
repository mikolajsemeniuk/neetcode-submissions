func majorityElement(nums []int) int {
    var count, out int
    for _, n := range nums {
        if count == 0 {
            out = n
        }

        if n == out {
            count++
			continue
        }
        
		count--
    }

    return out
}