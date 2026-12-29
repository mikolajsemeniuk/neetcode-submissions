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

    min := h.data[0]
    last := len(h.data) - 1
    h.data[0] = h.data[last]
    h.data = h.data[:last]
    if len(h.data) > 0 {
        h.down(0)
    }

    return min
}

func (h *MinHeap) Top() int {
    if len(h.data) == 0 {
        return -1
    }

    return h.data[0]
}

func (h *MinHeap) Heapify(nums []int) {
    h.data = append([]int{}, nums...)
    for i := len(h.data)/2 - 1; i >= 0; i-- {
        h.down(i)
    }
}

func (h *MinHeap) up(i int) {
    for i > 0 {
        parent := (i - 1) / 2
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
        left := 2*i + 1
        right := 2*i + 2
        smallest := i
        if left < n && h.data[left] < h.data[smallest] {
            smallest = left
        }

        if right < n && h.data[right] < h.data[smallest] {
            smallest = right
        }

        if smallest == i {
            return
        }
        
        h.data[i], h.data[smallest] = h.data[smallest], h.data[i]
        i = smallest
    }
}