type item struct {num, freq int}

type Heap []item

func (h Heap) Len() int { return len(h) }
func (h Heap) Less(i, j int) bool { return h[i].freq < h[j].freq }
func (h Heap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *Heap) Push(v any) { *h = append(*h, v.(item)) }
func (h *Heap) Pop() any {
	out := (*h)[len(*h) - 1]
	*h = (*h)[:len(*h) - 1]
	return out
}

func topKFrequent(nums []int, n int) []int {
	seen := make(map[int]int, len(nums))
	for _, v := range nums {
		seen[v]++
	}

	h := &Heap{}
	heap.Init(h)
	for num, freq := range seen {
		heap.Push(h, item{num, freq})
		if h.Len() > n {
			heap.Pop(h)
		}
	}

	var out []int
	for h.Len() > 0 {
		v := heap.Pop(h).(item)
		out = append(out, v.num)
	}

	return out	
}
