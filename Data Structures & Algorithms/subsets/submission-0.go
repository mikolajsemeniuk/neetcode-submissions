import "slices"

func subsets(nums []int) [][]int {
    var out [][]int
    var tmp []int
    var fn func(n int)
    fn = func(n int) {
        out = append(out, slices.Clone(tmp))
        for i := n; i < len(nums); i++ {
            tmp = append(tmp, nums[i])
            fn(i + 1)
            tmp = tmp[:len(tmp)-1]
        }
    }

    fn(0)

    return out
}