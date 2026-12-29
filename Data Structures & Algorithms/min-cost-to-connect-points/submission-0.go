type item struct{ node, weight int }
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

func minCostConnectPoints(points [][]int) int {
	n := len(points)

	pending := &queue{{0, 0}}
	heap.Init(pending)
	seen := make([]bool, n)

	var total, count int
	for pending.Len() > 0 && count < n {
		top := heap.Pop(pending).(item)
		if seen[top.node] {
			continue
		}

		seen[top.node] = true
		total += top.weight
		count++

		for v := 0; v < n; v++ {
			if !seen[v] {
				w := abs(points[top.node][0]-points[v][0]) +
					abs(points[top.node][1]-points[v][1])
				heap.Push(pending, item{v, w})
			}
		}
	}

	return total
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}