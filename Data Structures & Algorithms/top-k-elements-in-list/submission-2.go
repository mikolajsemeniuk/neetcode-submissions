type Item struct { num, freq int }

type Heap []Item

func (h Heap) Len() int           { return len(h) }
func (h Heap) Less(i, j int) bool { return h[i].freq < h[j].freq }
func (h Heap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *Heap) Push(v any)        { *h = append(*h, v.(Item)) }
func (h *Heap) Pop() any {
	out := (*h)[len(*h) - 1]
	*h = (*h)[:len(*h) - 1]
	return out 
}

func topKFrequent(nums []int, k int) []int {
	seen := make(map[int]int, len(nums))
	for _, v := range nums {
		seen[v]++
	}

	h := &Heap{}
	heap.Init(h)
	for n, f := range seen {
		heap.Push(h, Item{n, f})
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	var out []int
	for h.Len() > 0 {
		item := heap.Pop(h).(Item)
		out = append(out, item.num)
	}

	return out
}
