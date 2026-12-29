type Item struct { num, freq int }

type Heap []Item

func (h Heap) Len() int { return len(h) }
func (h Heap) Less(i, j int) bool { return h[i].freq < h[j].freq }
func (h Heap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *Heap) Push(v any) { *h = append(*h, v.(Item)) }
func (h *Heap) Pop() any {
	out := (*h)[len(*h) - 1]
	*h = (*h)[:len(*h) - 1]
	return out
}

func topKFrequent(nums []int, n int) []int {
	groups := map[int]int{}
	for _, v := range nums {
		groups[v]++
	}

	h := &Heap{}
	heap.Init(h)
	for k, v := range groups {
		heap.Push(h, Item{k, v})
		if h.Len() > n {
			heap.Pop(h)
		}
	}

	var out []int
	for h.Len() > 0 {
		v := heap.Pop(h).(Item)
		out = append(out, v.num)
	}

	return out
}
