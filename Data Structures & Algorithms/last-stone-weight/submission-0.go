type MaxHeap []int

func (h MaxHeap) Len() int           { return len(h) }
func (h MaxHeap) Less(i, j int) bool { return h[i] > h[j] }
func (h MaxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *MaxHeap) Push(v any)        { *h = append(*h, v.(int)) }
func (h *MaxHeap) Pop() any {
    tmp := *h
    n := len(tmp)
    out := tmp[n-1]
    *h = tmp[:n-1]
    return out
}

func lastStoneWeight(stones []int) int {
    h := &MaxHeap{}
    for _, s := range stones {
        *h = append(*h, s)
    }
    heap.Init(h)

    for h.Len() > 1 {
        y := heap.Pop(h).(int)
        x := heap.Pop(h).(int)
        if y != x {
            heap.Push(h, y-x)
        }
    }

    if h.Len() == 0 {
        return 0
    }

    return (*h)[0]
}
