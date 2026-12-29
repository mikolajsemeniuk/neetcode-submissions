func topologicalSort(n int, edges [][]int) []int {
	graph := make([][]int, n)
	degrees := make([]int, n)
	for _, e := range edges {
		u, v := e[0], e[1]
		graph[u] = append(graph[u], v)
		degrees[v]++
	}

	var queue []int
	for i := range n {
		if degrees[i] == 0 {
			queue = append(queue, i)
		}
	}

	var out []int
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		out = append(out, node)

		for _, v := range graph[node] {
			degrees[v]--
			if degrees[v] == 0 {
				queue = append(queue, v)
			}
		}
	}

	if len(out) < n {
		return nil
	}

	return out
}
