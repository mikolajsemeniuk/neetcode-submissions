func maxSlidingWindow(nums []int, k int) []int {
    var in, out []int
    for i, v := range nums {
        if len(in) > 0 && in[0] <= i - k {
            in = in[1:]
        }

        for len(in) > 0 && nums[in[len(in) - 1]] < v {
            in = in[:len(in) - 1]
        }

        in = append(in, i)

        if i >= k - 1 {
            out = append(out, nums[in[0]])
        }
    }

    return out
}
