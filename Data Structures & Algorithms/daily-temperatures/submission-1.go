func dailyTemperatures(temperatures []int) []int {
	out := make([]int, len(temperatures))
	var stack []int
	for i, v := range temperatures {
		for len(stack) > 0 && temperatures[stack[len(stack) - 1]] < v {
			prev := stack[len(stack) - 1]
			stack = stack[:len(stack) - 1]
			out[prev] = i - prev
		}
		
		stack = append(stack, i)
	}

	return out
}
