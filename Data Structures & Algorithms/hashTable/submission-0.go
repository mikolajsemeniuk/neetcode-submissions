type HashTable struct {
	data     map[int]int
	capacity int
}

func NewHashTable(capacity int) *HashTable {
	return &HashTable{
		data:     make(map[int]int, capacity),
		capacity: capacity,
	}
}

func (ht *HashTable) Insert(key, value int) {
	ht.data[key] = value
	if len(ht.data) >= ht.capacity/2 {
		ht.Resize()
	}
}

func (ht *HashTable) Get(key int) int {
	val, ok := ht.data[key]
	if !ok {
		return -1
	}
	return val
}

func (ht *HashTable) Remove(key int) bool {
	_, seen := ht.data[key]
	if !seen {
		return false
	}
	delete(ht.data, key)
	return true
}

func (ht *HashTable) GetSize() int {
	return len(ht.data)
}

func (ht *HashTable) GetCapacity() int {
	return ht.capacity
}

func (ht *HashTable) Resize() {
	ht.capacity *= 2
	x := make(map[int]int, ht.capacity)
	for k, v := range ht.data {
		x[k] = v
	}
	ht.data = x
}