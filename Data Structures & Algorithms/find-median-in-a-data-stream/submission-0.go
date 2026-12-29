type MinHeap []int

func (h MinHeap) Len() int            { return len(h) }
func (h MinHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h MinHeap) Less(i, j int) bool  { return h[i] < h[j] }
func (h *MinHeap) Push(v any)         { *h = append(*h, v.(int)) }
func (h *MinHeap) Pop() any {
    out := (*h)[len(*h)-1]
    *h = (*h)[:len(*h)-1]
    return out
}

type MaxHeap []int

func (h MaxHeap) Len() int            { return len(h) }
func (h MaxHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h MaxHeap) Less(i, j int) bool  { return h[i] > h[j] }
func (h *MaxHeap) Push(v any)         { *h = append(*h, v.(int)) }
func (h *MaxHeap) Pop() any {
    out := (*h)[len(*h)-1]
    *h = (*h)[:len(*h)-1]
    return out
}

type MedianFinder struct {
    maxHeap MaxHeap
    minHeap MinHeap
}


func Constructor() MedianFinder {
    return MedianFinder{MaxHeap{}, MinHeap{}}
}

func (f *MedianFinder) AddNum(num int)  {
    heap.Push(&f.maxHeap, num)
    heap.Push(&f.minHeap, heap.Pop(&f.maxHeap).(int))
	if f.minHeap.Len() > f.maxHeap.Len() {
		heap.Push(&f.maxHeap, heap.Pop(&f.minHeap).(int))
	}
}

func (f *MedianFinder) FindMedian() float64 {
    if f.maxHeap.Len() > f.minHeap.Len() {
		return float64(f.maxHeap[0])
	}

	return float64(f.maxHeap[0] + f.minHeap[0]) / 2.0
}
