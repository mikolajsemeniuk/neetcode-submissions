type item struct {
    node, dist int
}

type queue []item

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].dist < q[j].dist }
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(v any) { *q = append(*q, v.(item)) }
func (q *queue) Pop() any {
    tmp := *q
    out := tmp[len(tmp) - 1]
    *q = tmp[:len(tmp) - 1]
    return out
}

func shortestPath(n int, edges [][]int, src int) map[int]int {
    graph := make(map[int][][2]int, n)
    for _, edge := range edges {
        from, to, weight := edge[0], edge[1], edge[2]
        graph[from] = append(graph[from], [2]int{to, weight})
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
        if top.dist > out[top.node] {
            continue
        }

        for _, edge := range graph[top.node] {
            to, weight := edge[0], edge[1]
            total := top.dist + weight

            if out[to] == -1 || total < out[to] {
                out[to] = total
                heap.Push(pending, item{to, total})
            }
        }
    }

    return out
}
