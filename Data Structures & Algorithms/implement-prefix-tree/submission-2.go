type PrefixTree struct {
	children [26]*PrefixTree
	isEnd bool
}

func Constructor() PrefixTree {
	return PrefixTree{}
}

func (t *PrefixTree) Insert(word string) {
	node := t
	for i := 0; i < len(word); i++ {
		key := word[i] - 'a'
		if node.children[key] == nil {
			node.children[key] = &PrefixTree{}
		}

		node = node.children[key]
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
		key := s[i] - 'a'
		if node.children[key] == nil {
			return nil
		}

		node = node.children[key]
	}

	return node
}
