type Heap [][]int

func dist(p []int) int { return p[0]*p[0] + p[1]*p[1] }

func (h Heap) Len() int           { return len(h) }
func (h Heap) Less(i, j int) bool { return dist(h[i]) > dist(h[j]) }
func (h Heap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *Heap) Push(x any)        { *h = append(*h, x.([]int)) }
func (h *Heap) Pop() any {
	tmp := *h
	n := len(tmp)
	out := tmp[n-1]
	*h = tmp[:n-1]
	return out
}

func kClosest(points [][]int, k int) [][]int {
	h := &Heap{}
	for _, v := range points {
		heap.Push(h, v)
		if h.Len() > k {
			heap.Pop(h) 
		}
	}

	return *h
}
