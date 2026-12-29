import "slices"

func permute(nums []int) [][]int {
    var out [][]int
    
	var fn func(start int)
    fn = func(start int) {
        if start == len(nums) {
            out = append(out, slices.Clone(nums))
            return
        }

        for i := start; i < len(nums); i++ {
            nums[start], nums[i] = nums[i], nums[start]
            fn(start + 1)
            nums[start], nums[i] = nums[i], nums[start]
        }
    }

    fn(0)

    return out
}