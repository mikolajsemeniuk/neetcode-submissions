type PrefixTree struct {
	children [26]*PrefixTree
	isEnd    bool
}

func Constructor() PrefixTree {
	return PrefixTree{}
}

func (t *PrefixTree) Insert(word string) {
	node := t
	for i := 0; i < len(word); i++ {
		id := word[i] - 'a'
		if node.children[id] == nil {
			node.children[id] = &PrefixTree{}
		}

		node = node.children[id]
	}

	node.isEnd = true
}

func (t *PrefixTree) Search(word string) bool {
	node := t.find(word)
	return node != nil && node.isEnd
}

func (t *PrefixTree) StartsWith(prefix string) bool {
	return t.find(prefix) != nil
}

func (t *PrefixTree) find(s string) *PrefixTree {
	node := t
	for i := 0; i < len(s); i++ {
		idx := s[i] - 'a'
		if node.children[idx] == nil {
			return nil
		}

		node = node.children[idx]
	}

	return node
}