type Item struct {
	node, dist int
}

type PQ []Item

func (p PQ) Len() int            { return len(p) }
func (p PQ) Less(i, j int) bool  { return p[i].dist < p[j].dist }
func (p PQ) Swap(i, j int)       { p[i], p[j] = p[j], p[i] }
func (p *PQ) Push(x interface{}) { *p = append(*p, x.(Item)) }
func (p *PQ) Pop() interface{}   { old := *p; n := len(old); x := old[n-1]; *p = old[:n-1]; return x }

func shortestPath(n int, edges [][]int, src int) map[int]int {
	adj := make(map[int][][2]int)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], [2]int{e[1], e[2]})
	}

	dist := make(map[int]int)
	for i := 0; i < n; i++ {
		dist[i] = -1
	}

	dist[src] = 0
	pq := &PQ{{src, 0}}
	heap.Init(pq)

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(Item)
		if cur.dist > dist[cur.node] {
			continue
		}

		for _, nb := range adj[cur.node] {
			nd := cur.dist + nb[1]
			if dist[nb[0]] == -1 || nd < dist[nb[0]] {
				dist[nb[0]] = nd
				heap.Push(pq, Item{nb[0], nd})
			}
		}
	}
	
	return dist
}