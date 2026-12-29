import "slices"

type HashTable struct {
    buckets [][]entry
    size, capacity int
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

func (h *HashTable) Insert(key, val int) {
    hash := h.hash(key)
    for i, v := range h.buckets[hash] {
        if v.key == key {
            h.buckets[hash][i].val = val
            return
        }
    }

    h.buckets[hash] = append(h.buckets[hash], entry{key, val})
    h.size++
    if h.size >= h.capacity / 2 {
        h.Resize()
    }
}

func (h *HashTable) Get(key int) int {
    hash := h.hash(key)
    for _, v := range h.buckets[hash] {
        if v.key == key {
            return v.val
        }
    }

    return -1
}

func (h *HashTable) Remove(key int) bool {
    hash := h.hash(key)
    for i, v := range h.buckets[hash] {
        if v.key == key {
            h.buckets[hash] = slices.Delete(h.buckets[hash], i, i + 1)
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
    h.size = 0
    h.capacity *= 2
    h.buckets = make([][]entry, h.capacity)

    for _, b := range buckets {
        for _, e := range b {
            hash := h.hash(e.key)
            h.buckets[hash] = append(h.buckets[hash], entry{e.key, e.val})
            h.size++
        }
    }
}
