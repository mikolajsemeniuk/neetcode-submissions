
//   i
// ["1","2","+","3","*","4","-"]


// []
func evalRPN(tokens []string) int {
	stack := make([]int, 0, len(tokens))

	for _, v := range tokens {
		if v != "+" && v != "-" && v != "*" && v != "/" {
			d, _ := strconv.Atoi(v)
			stack = append(stack, d)
			continue
		}

		a := stack[len(stack) - 2]
		b := stack[len(stack) - 1]
		stack = stack[:len(stack) - 2]

		if v == "+" {
			stack = append(stack, a + b)
		} else if v == "-" {
			stack = append(stack, a - b)
		} else if v == "*" {
			stack = append(stack, a * b)
		} else if v == "/" {
			stack = append(stack, a / b)
		}
	}

	return stack[0]
}

