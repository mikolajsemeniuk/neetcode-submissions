func search(nums []int, target int) int {
    low, high := 0, len(nums)-1
    for low <= high {
        mid := low + (high-low)/2
        if nums[mid] == target {
            return mid
        }

        leftSorted := nums[low] <= nums[mid]
        if leftSorted && nums[low] <= target && target < nums[mid] {
            high = mid - 1
            continue
        }

        if !leftSorted && nums[mid] < target && target <= nums[high] {
            low = mid + 1
            continue
        }

        if leftSorted {
            low = mid + 1
			continue
        }
        
		high = mid - 1
    }
	
    return -1
}