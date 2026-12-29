type Heap []int

func (h Heap) Len() int           { return len(h) }
func (h Heap) Less(i, j int) bool { return h[i] < h[j] }
func (h Heap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *Heap) Push(v any)        { *h = append(*h, v.(int)) }
func (h *Heap) Pop() any {
	tmp := *h
	n := len(tmp)
	out := tmp[n-1]
	*h = tmp[:n-1]
	return out
}

func findKthLargest(nums []int, k int) int {
	h := &Heap{}
	heap.Init(h)

	for _, v := range nums {
		heap.Push(h, v)
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	return (*h)[0]
}
