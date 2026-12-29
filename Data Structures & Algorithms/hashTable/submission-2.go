type HashTable struct {
    buckets [][]entry
    size int
    capacity int
}

type entry struct {
    key, val int
}

func NewHashTable(capacity int) *HashTable {
    buckets := make([][]entry, capacity)
    return &HashTable{buckets: buckets, capacity: capacity}
}

func (h *HashTable) hash(key int) int {
    out := key % h.capacity
    if out < 0 {
        out += h.capacity
    }

    return out
}

func (h *HashTable) Insert(key, value int) {
    id := h.hash(key)
    for i, v := range h.buckets[id] {
        if v.key == key {
            h.buckets[id][i].val = value
            return
        }
    }

    h.buckets[id] = append(h.buckets[id], entry{key, value})
    h.size++
    if h.size >= h.capacity / 2 {
        h.Resize()
    }
}

func (h *HashTable) Get(key int) int {
    id := h.hash(key)
    for _, v := range h.buckets[id] {
        if v.key == key {
            return v.val
        }
    }

    return -1
}

func (h *HashTable) Remove(key int) bool {
    id := h.hash(key)
    for i, v := range h.buckets[id] {
        if v.key == key {
            h.buckets[id] = append(h.buckets[id][:i], h.buckets[id][i + 1:]...)
            h.size--
            return true
        }
    }

    return false
}

func (h *HashTable) GetSize() int {
    return h.size
}

func (h *HashTable) GetCapacity() int {
    return h.capacity
}

func (h *HashTable) Resize() {
    buckets := h.buckets
    h.capacity *= 2
    h.buckets = make([][]entry, h.capacity)
    h.size = 0
    for _, b := range buckets {
        for _, e := range b {
            id := h.hash(e.key)
            h.buckets[id] = append(h.buckets[id], entry{e.key, e.val})
            h.size++
        }
    }
}
