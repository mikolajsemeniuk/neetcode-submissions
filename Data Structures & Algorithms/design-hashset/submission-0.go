type MyHashSet struct {
	data map[int]struct{}
}

func Constructor() MyHashSet {
    return MyHashSet{data: map[int]struct{}{}}
}

func (s *MyHashSet) Add(key int) {
    s.data[key] = struct{}{}
}

func (s *MyHashSet) Remove(key int) {
    delete(s.data, key)
}

func (s *MyHashSet) Contains(key int) bool {
    _, ok := s.data[key]
	return ok
}

/**
 * Your MyHashSet object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Add(key);
 * obj.Remove(key);
 * param_3 := obj.Contains(key);
 */
 