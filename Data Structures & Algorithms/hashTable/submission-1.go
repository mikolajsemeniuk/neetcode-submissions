type entry struct {
	key, val int
}

type HashTable struct {
	buckets  [][]entry
	size     int
	capacity int
}

func NewHashTable(capacity int) *HashTable {
	return &HashTable{
		buckets:  make([][]entry, capacity),
		capacity: capacity,
	}
}

func (ht *HashTable) hash(key int) int {
	h := key % ht.capacity
	if h < 0 {
		h += ht.capacity
	}
	return h
}

func (ht *HashTable) Insert(key, value int) {
	idx := ht.hash(key)
	for i, e := range ht.buckets[idx] {
		if e.key == key {
			ht.buckets[idx][i].val = value
			return
		}
	}
	ht.buckets[idx] = append(ht.buckets[idx], entry{key, value})
	ht.size++
	if ht.size >= ht.capacity/2 {
		ht.Resize()
	}
}

func (ht *HashTable) Get(key int) int {
	idx := ht.hash(key)
	for _, e := range ht.buckets[idx] {
		if e.key == key {
			return e.val
		}
	}
	return -1
}

func (ht *HashTable) Remove(key int) bool {
	idx := ht.hash(key)
	for i, e := range ht.buckets[idx] {
		if e.key == key {
			ht.buckets[idx] = append(ht.buckets[idx][:i], ht.buckets[idx][i+1:]...)
			ht.size--
			return true
		}
	}
	return false
}

func (ht *HashTable) GetSize() int {
	return ht.size
}

func (ht *HashTable) GetCapacity() int {
	return ht.capacity
}

func (ht *HashTable) Resize() {
	old := ht.buckets
	ht.capacity *= 2
	ht.buckets = make([][]entry, ht.capacity)
	ht.size = 0
	for _, bucket := range old {
		for _, e := range bucket {
			idx := ht.hash(e.key)
			ht.buckets[idx] = append(ht.buckets[idx], entry{e.key, e.val})
			ht.size++
		}
	}
}