type MinHeap []int

func (h MinHeap) Len() int            { return len(h) }
func (h MinHeap) Less(i, j int) bool  { return h[i] < h[j] }
func (h MinHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *MinHeap) Push(x any)         { *h = append(*h, x.(int)) }
func (h *MinHeap) Pop() any {
    old := *h
    n := len(old)
    x := old[n-1]
    *h = old[:n-1]
    return x
}

type KthLargest struct {
    k int
    h *MinHeap
}

func Constructor(k int, nums []int) KthLargest {
    h := &MinHeap{}
    out := KthLargest{k: k, h: h}
    for _, n := range nums {
        out.Add(n)
    }

    return out
}

func (l *KthLargest) Add(val int) int {
    if l.h.Len() < l.k {
        heap.Push(l.h, val)
		return (*l.h)[0]
    } 
	
	if val > (*l.h)[0] {
        heap.Pop(l.h)
        heap.Push(l.h, val)
    }

    return (*l.h)[0]
}