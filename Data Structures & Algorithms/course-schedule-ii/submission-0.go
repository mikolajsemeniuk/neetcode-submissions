func findOrder(numCourses int, prerequisites [][]int) []int {
    edges := make([][]int, numCourses)
    degrees := make([]int, numCourses)

	for _, v := range prerequisites {
		p, q := v[0], v[1]
		edges[q] = append(edges[q], p)
		degrees[p]++
	}

	var queue []int
	for i := range numCourses {
		if degrees[i] == 0 {
			queue = append(queue, i)
		}
	}

	order := make([]int, 0, numCourses)
	for len(queue) > 0 {
		top := queue[0]
		queue = queue[1:]
		order = append(order, top)

		for _, next := range edges[top] {
			degrees[next]--
			if degrees[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	if len(order) != numCourses {
		return nil
	}

	return order
}
