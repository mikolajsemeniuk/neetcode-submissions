type item struct {num, freq int}

type Heap []item

func (h Heap) Len() int           { return len(h) }
func (h Heap) Less(i, j int) bool { return h[i].freq < h[j].freq }
func (h Heap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *Heap) Push(v any)         { *h = append(*h, v.(item)) }
func (h *Heap) Pop() any {
	out := (*h)[len(*h) - 1]
	*h = (*h)[:len(*h) - 1]
	return out
}

func topKFrequent(nums []int, k int) []int {
	counts := make(map[int]int, len(nums))
	for _, v := range nums {
		counts[v]++
	}

	h := &Heap{}
	heap.Init(h)

	for num, freq := range counts {
        heap.Push(h, item{num, freq})
        if h.Len() > k {
            heap.Pop(h)
        }
    }

	out := make([]int, k)
	for i := 0; i < k; i++ {
		v := heap.Pop(h).(item)
		out[i] = v.num
	}

	return out
}
