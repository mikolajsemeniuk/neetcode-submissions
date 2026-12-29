type item struct{ length, right int }

type minHeap []item

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].length < h[j].length }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(v any)        { *h = append(*h, v.(item)) }
func (h *minHeap) Pop() any {
	tmp := *h
	n := len(tmp)
	out := tmp[n-1]
	*h = tmp[:n-1]
	return out
}

func minInterval(intervals [][]int, queries []int) []int {
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	order := make([]int, len(queries))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool {
		return queries[order[a]] < queries[order[b]]
	})

	out := make([]int, len(queries))
	h := &minHeap{}
	next := 0

	for _, v := range order {
		q := queries[v]

		for next < len(intervals) && intervals[next][0] <= q {
			l, r := intervals[next][0], intervals[next][1]
			heap.Push(h, item{length: r - l + 1, right: r})
			next++
		}

		for h.Len() > 0 && (*h)[0].right < q {
			heap.Pop(h)
		}

		if h.Len() > 0 {
			out[v] = (*h)[0].length
		} else {
			out[v] = -1
		}
	}

	return out
}