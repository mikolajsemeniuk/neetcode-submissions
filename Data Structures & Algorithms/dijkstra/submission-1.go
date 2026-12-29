type item struct {
    node, dist int
}

type queue []item

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].dist < q[j].dist }
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(v any) { *q = append(*q, v.(item)) }
func (q *queue) Pop() any { 
    old := *q
    out := old[len(old) - 1]
    *q = old[:len(old) - 1]
    return out
}

func shortestPath(n int, edges [][]int, src int) map[int]int {
    graph := map[int][][2]int{}
    for _, v := range edges {
        graph[v[0]] = append(graph[v[0]], [2]int{v[1], v[2]})
    }

    out := make(map[int]int, n)
    for i := range n {
        out[i] = -1
    }

    out[src] = 0
    q := &queue{{src, 0}}
    heap.Init(q)

    for q.Len() > 0 {
        actual := heap.Pop(q).(item)
        node := actual.node
        distance := actual.dist
        if distance > out[node] {
            continue
        }

        for _, edge := range graph[actual.node] {
            start := edge[0]
            cost := edge[1]
            candidate := distance + cost
            position := out[start]
            if position != -1 && candidate >= position {
				continue
			}

            out[start] = candidate
			heap.Push(q, item{start, candidate})
        }
    }

    return out
}
