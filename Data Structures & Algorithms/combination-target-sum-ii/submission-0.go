import "slices"

func combinationSum2(nums []int, target int) [][]int {
    sort.Ints(nums)
    var out [][]int
    var tmp []int

    var dfs func(start, remain int)
    dfs = func(start, remain int) {
        if remain == 0 {
            out = append(out, slices.Clone(tmp))
            return
        }

        for i := start; i < len(nums); i++ {
            if nums[i] > remain {
                break
            }

            if i > start && nums[i] == nums[i-1] {
                continue
            }

            tmp = append(tmp, nums[i])
            dfs(i+1, remain-nums[i])
            tmp = tmp[:len(tmp)-1]
        }
    }

    dfs(0, target)

    return out
}
