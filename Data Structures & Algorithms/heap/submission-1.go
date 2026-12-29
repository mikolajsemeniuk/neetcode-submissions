type MinHeap struct {
	data []int
}

func NewMinHeap() *MinHeap {
	return &MinHeap{}
}

func (h *MinHeap) Push(val int) {
	h.data = append(h.data, val)
	h.up(len(h.data) - 1)
}

func (h *MinHeap) Pop() int {
	if len(h.data) == 0 {
		return -1
	}

	out := h.data[0]
	last := len(h.data) - 1
	h.data[0] = h.data[last]
	h.data = h.data[:last]
	h.down(0)
	return out
}

func (h *MinHeap) Top() int {
	if len(h.data) == 0 {
		return -1
	}

	return h.data[0]
}

func (h *MinHeap) Heapify(nums []int) {
	h.data = nums
	for i := len(h.data) / 2 - 1; i >= 0; i-- {
		h.down(i)
	}
}

func (h *MinHeap) up(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		// max-heap: h.data[i] <= h.data[parent]
		if h.data[i] >= h.data[parent] {
			return
		}

		h.data[i], h.data[parent] = h.data[parent], h.data[i]
		i = parent
	}
}

func (h *MinHeap) down(i int) {
	n := len(h.data)
	for {
		left := 2 * i + 1
		right := 2 * i + 2
		low := i

		// max-heap: left < n && h.data[left] > h.data[low]
		if left < n && h.data[left] < h.data[low] {
			low = left
		}

		// max-heap: right < n && h.data[right] > h.data[low]
		if right < n && h.data[right] < h.data[low] {
			low = right
		}

		if low == i {
			return
		}

		h.data[i], h.data[low] = h.data[low], h.data[i]
		i = low
	}
}