type LinkedList struct {
    head *Node
}

type Node struct {
    val int
    next *Node
}

func NewLinkedList() *LinkedList {
    return &LinkedList{}
}

func (l *LinkedList) Get(index int) int {
    node := l.head
    for ; node != nil && index > 0; index-- {
        node = node.next
    }

    if node == nil {
        return -1
    }

    return node.val
}

func (l *LinkedList) InsertHead(val int) {
    l.head = &Node{val, l.head}
}

func (l *LinkedList) InsertTail(val int) {
    node := &l.head
    for *node != nil {
        node = &(*node).next
    }

    *node = &Node{val: val}
}

func (l *LinkedList) Remove(index int) bool {
    node := &l.head
    for ; *node != nil && index > 0; index-- {
        node = &(*node).next
    }

    if *node == nil {
        return false
    }

    *node = (*node).next
    return true
}

func (l *LinkedList) Set(index, val int) bool {
	node := l.head
	for ; node != nil && index > 0; index-- {
		node = node.next
	}
	
    if node == nil {
		return false
	}

	node.val = val
	return true
}

func (l *LinkedList) GetValues() []int {
    var out []int
    for node := l.head; node != nil; node = node.next {
        out = append(out, node.val)
    }

    return out
}
