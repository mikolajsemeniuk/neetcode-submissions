func threeSum(nums []int) [][]int {
    sort.Ints(nums)
    var result [][]int

    for i := 0; i < len(nums)-2; i++ {
        // Omit duplicates for first element.
        if i > 0 && nums[i] == nums[i-1] {
            continue
        }
		
        // If the smallest element is greater than 0, 3 sum cannot be made.
        if nums[i] > 0 {
            break
        }

        left, right := i+1, len(nums)-1
        for left < right {
            sum := nums[i] + nums[left] + nums[right]
            if sum == 0 {
                result = append(result, []int{nums[i], nums[left], nums[right]})
                left++
                right--
                
				// Omit duplicates.
                for left < right && nums[left] == nums[left-1] {
                    left++
                }

				// Omit duplicates.
                for left < right && nums[right] == nums[right+1] {
                    right--
                }
            } else if sum < 0 {
                left++
            } else {
                right--
            }
        }
    }

    return result
}