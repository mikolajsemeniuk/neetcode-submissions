func mergesort(nums []int) []int {
    n := len(nums)
    if n <= 1 {
        return nums
    }
	
    mid := n / 2
    return merge(mergesort(nums[:mid]), mergesort(nums[mid:]))
}

func merge(left, right []int) []int {
    out := make([]int, 0, len(left)+len(right))
    i, j := 0, 0
    for i < len(left) && j < len(right) {
        if left[i] <= right[j] {
            out = append(out, left[i])
            i++
        } else {
            out = append(out, right[j])
            j++
        }
    }

    out = append(out, left[i:]...)
    out = append(out, right[j:]...)

    return out
}

func sortArray(nums []int) []int {
    return mergesort(nums)
}
