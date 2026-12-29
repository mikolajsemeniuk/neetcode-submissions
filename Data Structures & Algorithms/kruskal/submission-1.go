func minimumSpanningTree(n int, edges [][]int) int {
	sort.Slice(edges, func(i, j int) bool {
		return edges[i][2] < edges[j][2]
	})

	parents := make([]int, n)
	for i := range n {
		parents[i] = i
	}

	var find func(v int) int
	find = func(v int) int {
		if parents[v] != v {
			parents[v] = find(parents[v])
		}

		return parents[v]
	}

	var total, count int
	for _, e := range edges {
		r1, r2 := find(e[0]), find(e[1])
		if r1 == r2 {
			continue
		}

		parents[r1] = r2
		total += e[2]
		count++
	}

	if count < n - 1 {
		return -1
	}

	return total
}
