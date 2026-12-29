func minimumSpanningTree(n int, edges [][]int) int {
	sort.Slice(edges, func(i, j int) bool {
		return edges[i][2] < edges[j][2]
	})

	groups := make([]int, n)
	for i := range n {
		groups[i] = i
	}

	var find func(i int) int
	find = func(i int) int {
		if groups[i] != i {
			groups[i] = find(groups[i])
		}

		return groups[i]
	}

	var total, count int
	for _, v := range edges {
		r1, r2 := find(v[0]), find(v[1])
		if r1 == r2 {
			continue
		}

		groups[r1] = r2
		total += v[2]
		count++
	}

	if count < n - 1 {
		return -1
	}

	return total
}
