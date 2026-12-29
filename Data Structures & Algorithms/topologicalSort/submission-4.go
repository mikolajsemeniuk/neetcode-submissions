func topologicalSort(n int, edges [][]int) []int {
	graph := make(map[int][]int, n)
	degrees := make([]int, n)
	for _, e := range edges {
		u, v := e[0], e[1]
		graph[u] = append(graph[u], v)
		degrees[v]++
	}

	var queue []int
	for i, d := range degrees {
		if d == 0 {
			queue = append(queue, i)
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
