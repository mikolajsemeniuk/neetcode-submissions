func validTree(n int, edges [][]int) bool {
	if len(edges) != n-1 {
		return false
	}

	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}

	var find func(v int) int
	find = func(v int) int {
		if parent[v] != v {
			parent[v] = find(parent[v])
		}

		return parent[v]
	}

	union := func(x, y int) bool {
		r1, r2 := find(x), find(y)
		if r1 == r2 {
			return false
		}

		parent[r1] = r2
		return true
	}

	for _, e := range edges {
		if !union(e[0], e[1]) {
			return false
		}
	}

	return true
}