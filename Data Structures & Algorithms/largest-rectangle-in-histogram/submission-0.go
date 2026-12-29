func largestRectangleArea(heights []int) int {
    var stack []int
    var out int
    n := len(heights)

	for i := 0; i <= n; i++ {
        var h int
        if i < n {
            h = heights[i]
        }

        for len(stack) > 0 && heights[stack[len(stack)-1]] >= h {
            top := stack[len(stack)-1]
            stack = stack[:len(stack)-1]
            height := heights[top]

            width := i
            if len(stack) != 0 {
                width = i - stack[len(stack)-1] - 1
            }

            area := height * width
            if area > out {
                out = area
            }
        }

        stack = append(stack, i)
    }

    return out
}