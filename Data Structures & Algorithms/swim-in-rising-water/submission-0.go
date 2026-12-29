type item struct {t, r, c int}

type minHeap []item

func (h minHeap) Len() int            { return len(h) }
func (h minHeap) Less(i, j int) bool  { return h[i].t < h[j].t }
func (h minHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x interface{}) { *h = append(*h, x.(item)) }
func (h *minHeap) Pop() interface{} {
	tmp := *h
	n := len(tmp)
	out := tmp[n-1]
	*h = tmp[:n-1]
	return out
}

func swimInWater(grid [][]int) int {
	n := len(grid)
	visited := make([][]bool, n)
	for i := range visited {
		visited[i] = make([]bool, n)
	}

	h := &minHeap{{grid[0][0], 0, 0}}
	visited[0][0] = true
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for h.Len() > 0 {
		cur := heap.Pop(h).(item)
		if cur.r == n-1 && cur.c == n-1 {
			return cur.t
		}

		for _, d := range dirs {
			nr, nc := cur.r+d[0], cur.c+d[1]
			if nr < 0 || nc < 0 || nr >= n || nc >= n || visited[nr][nc] {
				continue
			}

			visited[nr][nc] = true
			nt := cur.t
			if grid[nr][nc] > nt {
				nt = grid[nr][nc]
			}
			
			heap.Push(h, item{nt, nr, nc})
		}
	}

	return -1
}