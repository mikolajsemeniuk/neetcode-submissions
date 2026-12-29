type item struct { node, weight int }
type queue []item

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].weight < q[j].weight }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(v any)        { *q = append(*q, v.(item)) }
func (q *queue) Pop() any {
	out := (*q)[len(*q) - 1]
	*q = (*q)[:len(*q) - 1]
	return out
}

func minimumSpanningTree(n int, edges [][]int) int {
	graph := make([][][2]int, n)
	for _, e := range edges {
		u, v, w := e[0], e[1], e[2]
		graph[u] = append(graph[u], [2]int{v, w})
		graph[v] = append(graph[v], [2]int{u, w})
	}

	pending := &queue{{0, 0}}
	seen := make([]bool, n)
	heap.Init(pending)

	var total, count int
	for pending.Len() > 0 {
		top := heap.Pop(pending).(item)
		if seen[top.node] {
			continue
		}

		seen[top.node] = true
		total += top.weight
		count++

		for _, edge := range graph[top.node] {
			to, weight := edge[0], edge[1]
			if !seen[to] {
				heap.Push(pending, item{to, weight})
			}
		}
	}
	
	if count < n {
		return -1
	}

	return total
}