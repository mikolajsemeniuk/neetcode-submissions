
type item struct {
	node, dist int
}

type queue []item

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].dist < q[j].dist }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(v any)        { *q = append(*q, v.(item)) }
func (q *queue) Pop() any {
	tmp := *q
	n := len(tmp)
	out := tmp[n-1]
	tmp = tmp[:n-1]
	*q = tmp
	return out
}

func shortestPath(n int, edges [][]int, src int) map[int]int {
	graph := make(map[int][][2]int, n)
	for _, v := range edges {
		src := v[0]
		dst := v[1]
		size := v[2]
		graph[src] = append(graph[src], [2]int{dst, size})
	}

	out := make(map[int]int, n)
	for i := range n {
		out[i] = -1
	}

	out[src] = 0
	q := &queue{{src, 0}}
	heap.Init(q)

	for q.Len() > 0 {
		active := heap.Pop(q).(item)
		node := active.node
		dist := active.dist
		if dist > out[node] {
			continue
		}

		for _, edge := range graph[node] {
			dst := edge[0]
			size := edge[1]
			width := dist + size
			actual := out[dst]

			// First time to destination, always update.
			if actual == -1 {
				out[dst] = width
				heap.Push(q, item{dst, width})
				continue
			}

			// Subsequent updates: only if the candidate is better.
			if width < actual {
				out[dst] = width
				heap.Push(q, item{dst, width})
			}
		}
	}

	return out
}

// func TestShortestPath(t *testing.T) {
// 	n := 3
// 	src := 0
// 	edges := [][]int{
// 		{0, 1, 1},
// 		{0, 2, 5},
// 		{1, 2, 1},
// 		{2, 1, 1},
// 	}
// 	got := shortestPath(n, edges, src)
// 	want := map[int]int{0: 0, 1: 1, 2: 2}
// 	if !reflect.DeepEqual(got, want) {
// 		t.Errorf("shortestPath() = %v, chcemy %v", got, want)
// 	}
// }
