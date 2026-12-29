type LinkedList struct {
    head Node
}

type Node struct {
	val  int
	next *Node
}

func NewLinkedList() *LinkedList {
	return &LinkedList{}
}

func (l *LinkedList) Get(index int) int {
    node := l.head.next
    for ; node != nil && index > 0; index-- {
        node = node.next
    }

    if node == nil {
        return -1
    }

    return node.val
}

func (l *LinkedList) InsertHead(val int) {
    l.head.next = &Node{val, l.head.next}
}

func (l *LinkedList) InsertTail(val int) {
    node := &l.head
    for node.next != nil {
        node = node.next
    }

    node.next = &Node{val: val}
}

func (l *LinkedList) Remove(index int) bool {
    node := &l.head
    for ; node.next != nil && index > 0; index-- {
        node = node.next
    }

    if node.next == nil {
        return false
    }

    node.next = node.next.next
    return true
}

func (l *LinkedList) Set(index, val int) bool {
    node := l.head.next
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
    for n := l.head.next; n != nil; n = n.next {
        out = append(out, n.val)
    }

    return out
}
