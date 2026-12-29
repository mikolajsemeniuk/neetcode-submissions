type item struct {node, weight int}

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

func networkDelayTime(times [][]int, n int, k int) int {
	graph := map[int][][2]int{}
	for _, t := range times {
		from, to, weight := t[0], t[1], t[2]
		graph[from] = append(graph[from], [2]int{to, weight})
	}

	dist := map[int]int{}
	for i := 1; i <= n; i++ {
		dist[i] = -1
	}
	dist[k] = 0

	pending := &queue{{node: k, weight: 0}}
	heap.Init(pending)
	for pending.Len() > 0 {
		top := heap.Pop(pending).(item)
		if dist[top.node] < top.weight {
			continue
		}

		for _, edge := range graph[top.node] {
			next, weight := edge[0], edge[1]
			total := top.weight + weight

			if dist[next] == -1 || total < dist[next] {
				dist[next] = total
				heap.Push(pending, item{node: next, weight: total})
			}
		}
	}

	var out int
	for i := 1; i <= n; i++ {
		if dist[i] == -1 {
			return -1
		}

		out = max(out, dist[i])
	}

	return out
}