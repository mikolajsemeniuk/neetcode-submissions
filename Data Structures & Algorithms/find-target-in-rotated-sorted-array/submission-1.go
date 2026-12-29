func search(nums []int, target int) int {
    low, high := 0, len(nums)-1
    for low <= high {
        mid := low + (high-low)/2
        if nums[mid] == target {
            return mid
        }

        sorted := nums[low] <= nums[mid]
        if sorted && nums[low] <= target && target < nums[mid] {
            high = mid - 1
            continue
        }

        if !sorted && nums[mid] < target && target <= nums[high] {
            low = mid + 1
            continue
        }

        if sorted {
            low = mid + 1
			continue
        }
        
		high = mid - 1
    }

    return -1
}