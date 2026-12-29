type item struct { node, weight int }

type queue []item

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].weight < q[j].weight }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(v any)        { *q = append(*q, v.(item)) }
func (q *queue) Pop() any { 
	out := (*q)[len(*q)-1]
	*q = (*q)[:len(*q)-1]
	return out
}

func shortestPath(n int, edges [][]int, src int) map[int]int {
	graph := make(map[int][][2]int, n)
	for _, e := range edges {
		u, v, w := e[0], e[1], e[2]
		graph[u] = append(graph[u], [2]int{v, w})
	}

	out := make(map[int]int, n)
	for i := range n {
		out[i] = -1
	}

	out[src] = 0
	pending := &queue{{src, 0}}
	heap.Init(pending)

	for pending.Len() > 0 {
		top := heap.Pop(pending).(item)
		if out[top.node] < top.weight {
			continue
		}

		for _, edge := range graph[top.node] {
			to, weight := edge[0], edge[1]
			total := top.weight + weight
			if out[to] == -1 || out[to] > total {
				out[to] = total
				heap.Push(pending, item{to, total})
			}
		}
	}

	return out
}
