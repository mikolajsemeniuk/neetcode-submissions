type TrieNode struct {
    children [26]*TrieNode
    isEnd    bool
}

type WordDictionary struct {
    root *TrieNode
}

func Constructor() WordDictionary {
    return WordDictionary{root: &TrieNode{}}
}

func (this *WordDictionary) AddWord(word string) {
    node := this.root
    for i := 0; i < len(word); i++ {
        c := word[i] - 'a'
        if node.children[c] == nil {
            node.children[c] = &TrieNode{}
        }
		
        node = node.children[c]
    }

    node.isEnd = true
}

func (this *WordDictionary) Search(word string) bool {
    return search(this.root, word, 0)
}

func search(node *TrieNode, word string, index int) bool {
    if node == nil {
        return false
    }

    if index == len(word) {
        return node.isEnd
    }

    c := word[index]
    if c != '.' {
    	return search(node.children[c-'a'], word, index+1)
    }

	for i := 0; i < 26; i++ {
		if node.children[i] != nil && search(node.children[i], word, index+1) {
			return true
		}
	}

	return false
}