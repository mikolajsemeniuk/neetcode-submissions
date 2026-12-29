type item struct {
	node, weight int
}
type queue []item

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].weight < q[j].weight }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(v any)        { *q = append(*q, v.(item)) }
func (q *queue) Pop() any {
	in := *q
	n := len(in)
	out := in[n-1]
	*q = in[:n-1]
	return out
}

func minimumSpanningTree(n int, edges [][]int) int {
	// Build undirected adjacency list: node -> list of {neighbor, weight}.
	graph := make(map[int][][2]int, n)
	for _, e := range edges {
		u, v, w := e[0], e[1], e[2]
		
		// Both directions (undirected).
		graph[u] = append(graph[u], [2]int{v, w})
		graph[v] = append(graph[v], [2]int{u, w}) 
	}

	seen := make([]bool, n) 
	q := &queue{{0, 0}}           
	heap.Init(q)

	// Sum of MST edge weights, vertices added so far.
	total, count := 0, 0 
	for q.Len() > 0 {
		active := heap.Pop(q).(item)
		if seen[active.node] {
			// Stale entry, vertex already in the MST, skip it.
			continue
		}
		
		seen[active.node] = true
		total += active.weight
		count++

		// Offer each edge to neighbours that are still outside the MST.
		for _, edge := range graph[active.node] {
			next, w := edge[0], edge[1]
			if !seen[next] {
				heap.Push(q, item{next, w}) // key = single edge weight (not cumulative)
			}
		}
	}

	// Vertex was unreachable, graph is not connected.
	if count < n {
		return -1
	}

	return total
}