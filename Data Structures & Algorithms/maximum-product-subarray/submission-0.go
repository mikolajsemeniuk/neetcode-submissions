func maxProduct(nums []int) int {
    if len(nums) == 0 {
        return 0
    }

    result := nums[0]
    curMax, curMin := nums[0], nums[0]

    for i := 1; i < len(nums); i++ {
        n := nums[i]

        if n < 0 {
            // ujemna liczba odwraca role max i min
            curMax, curMin = curMin, curMax
        }

        curMax = max(n, curMax*n)
        curMin = min(n, curMin*n)

        result = max(result, curMax)
    }

    return result
}