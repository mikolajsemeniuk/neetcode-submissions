type Item struct{ Num, Freq int }

type Heap []Item
    
func (h Heap) Len() int           { return len(h) }
func (h Heap) Less(i, j int) bool { return h[i].Freq < h[j].Freq }
func (h Heap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *Heap) Push(v any)        {*h = append(*h, v.(Item)) }
func (h *Heap) Pop() any {
	tmp := *h
	last := len(tmp) - 1
	out := tmp[last]
	*h = tmp[:last]
	return out
}

func topKFrequent(nums []int, n int) []int {
	seen := map[int]int{}
	for _, v := range nums {
		seen[v]++
	}

	h := &Heap{}
	heap.Init(h)
	for k, v := range seen {
		heap.Push(h, Item{Num: k, Freq: v})
		if h.Len() > n {
			heap.Pop(h)
		}
	}

	var out []int
	for h.Len() > 0 {
		item := heap.Pop(h).(Item)
		out = append(out, item.Num)
	}

	return out
}
