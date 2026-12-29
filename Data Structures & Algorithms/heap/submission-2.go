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
		j := (i - 1) / 2
		if h.data[i] >= h.data[j] {
			return
		}

		h.data[i], h.data[j] = h.data[j], h.data[i]
		i = j
	} 
}

func (h *MinHeap) down(i int) {
	n := len(h.data)
	for {
		left := 2 * i + 1
		right := 2 * i + 2
		j := i

		if left < n && h.data[left] < h.data[j] {
			j = left
		}

		if right < n && h.data[right] < h.data[j] {
			j = right
		}

		if j == i {
			return
		}

		h.data[i], h.data[j] = h.data[j], h.data[i]
		i = j
	}
}

// func TestMinHeap(t *testing.T) {
// 	h := NewMinHeap()

// 	if got := h.Pop(); got != -1 {
// 		t.Fatalf("Pop empty = %d, want -1", got)
// 	}
// 	if got := h.Top(); got != -1 {
// 		t.Fatalf("Top empty = %d, want -1", got)
// 	}

// 	h.Push(3)
// 	h.Push(1)
// 	h.Push(2)

// 	if got := h.Top(); got != 1 {
// 		t.Fatalf("Top = %d, want 1", got)
// 	}
// 	if got := h.Pop(); got != 1 {
// 		t.Fatalf("Pop = %d, want 1", got)
// 	}

// 	h.Heapify([]int{5, 4, 1})
// 	if got := h.Top(); got != 1 {
// 		t.Fatalf("after Heapify Top = %d, want 1", got)
// 	}
// }