func topologicalSort(n int, edges [][]int) []int {
	degrees := map[int]int{}
	for i := range n {
		degrees[i] = 0
	}

	graph := map[int][]int{}
	for _, e := range edges {
		u, v := e[0], e[1]
		graph[u] = append(graph[u], v)
		degrees[v]++
	}

	var queue []int
	for k, v := range degrees {
		if v == 0 {
			queue = append(queue, k)
		}
	}

	var out []int
	for i := 0; i < len(queue); i++ {
		item := queue[i]
		out = append(out, item)

		for _, next := range graph[item] {
			degrees[next]--
			if degrees[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	if len(out) < n {
		return nil
	}

	return out
}
