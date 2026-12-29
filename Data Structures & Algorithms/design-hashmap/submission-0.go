type MyHashMap struct {
	data map[int]int
}

func Constructor() MyHashMap {
    return MyHashMap{data: map[int]int{}}
}

func (m *MyHashMap) Put(key int, value int) {
    m.data[key] = value
}

func (m *MyHashMap) Get(key int) int {
    if v, ok := m.data[key]; ok {
		return v
	}

	return -1
}

func (m *MyHashMap) Remove(key int) {
    delete(m.data, key)
}

/**
 * Your MyHashMap object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Put(key,value);
 * param_2 := obj.Get(key);
 * obj.Remove(key);
 */