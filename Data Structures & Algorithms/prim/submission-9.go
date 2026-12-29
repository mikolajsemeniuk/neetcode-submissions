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
	graph := make(map[int][][2]int, n)
	for _, e := range edges {
		u, v, w := e[0], e[1], e[2]
		graph[u] = append(graph[u], [2]int{v, w})
		graph[v] = append(graph[v], [2]int{u, w})
	}

	pending := &queue{ {0, 0} }
	heap.Init(pending)
	seen := map[int]struct{}{}

	var total, count int
	for pending.Len() > 0 {
		top := heap.Pop(pending).(item)
		if _, ok := seen[top.node]; ok {
			continue
		}

		seen[top.node] = struct{}{}
		total += top.weight
		count++

		for _, edge := range graph[top.node] {
			v, w := edge[0], edge[1]
			if _, ok := seen[v]; !ok {
				heap.Push(pending, item{v, w})
			}
		}
	}

	if count < n {
		return -1
	}

	return total
}
