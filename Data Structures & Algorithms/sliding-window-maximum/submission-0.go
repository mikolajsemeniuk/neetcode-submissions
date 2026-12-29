func maxSlidingWindow(nums []int, k int) []int {
    var deque []int
    var out []int

    for i, v := range nums {
        if len(deque) > 0 && deque[0] <= i-k {
            deque = deque[1:]
        }

        for len(deque) > 0 && nums[deque[len(deque)-1]] < v {
            deque = deque[:len(deque)-1]
        }

        deque = append(deque, i)

        if i >= k-1 {
            out = append(out, nums[deque[0]])
        }
    }

    return out
}