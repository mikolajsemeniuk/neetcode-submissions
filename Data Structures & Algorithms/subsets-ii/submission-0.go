import "slices"

func subsetsWithDup(nums []int) [][]int {
    sort.Ints(nums)
    var out [][]int
    var tmp []int

    var fn func(start int)
    fn = func(start int) {
        out = append(out, slices.Clone(tmp))

        for i := start; i < len(nums); i++ {
            if i > start && nums[i] == nums[i-1] {
                continue
            }

            tmp = append(tmp, nums[i])
            fn(i + 1)
            tmp = tmp[:len(tmp)-1]
        }
    }

    fn(0)

    return out
}