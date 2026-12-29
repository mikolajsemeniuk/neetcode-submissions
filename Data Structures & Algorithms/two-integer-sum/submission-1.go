// 2, 3, 4, 5 -> 7
func twoSum(nums []int, target int) []int {
    seen := map[int]int{}
	for i, n := range nums {
		complement := target - n
		if j, ok := seen[complement]; ok {
			return []int{j, i}
		}

		seen[n] = i
	}

	return nil
}
