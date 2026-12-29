type LinkedList struct {
	head Node
}

type Node struct {
	val int
	next *Node
}

func NewLinkedList() *LinkedList {
	return &LinkedList{}
}

func (l *LinkedList) Get(index int) int {
	n := l.head.next
	for ; n != nil && index > 0; index-- {
		n = n.next
	}

	if n == nil {
		return -1 
	}

	return n.val
}

func (l *LinkedList) InsertHead(val int) {
	l.head.next = &Node{val, l.head.next}
}

func (l *LinkedList) InsertTail(val int) {
	n := &l.head
	for n.next != nil {
		n = n.next
	}

	n.next = &Node{val: val}
}

func (l *LinkedList) Remove(index int) bool {
	n := &l.head
	for ; n.next != nil && index > 0; index-- {
		n = n.next
	}

	if n.next == nil {
		return false
	}

	n.next = n.next.next
	return true
}

func (l *LinkedList) Set(index, val int) bool {
	n := l.head.next
	for ; n != nil && index > 0; index-- {
		n = n.next
	}

	if n == nil {
		return false
	}

	n.val = val
	return true
}

func (l *LinkedList) Insert(index, val int) bool {
	n := &l.head
	for ; n.next != nil && index > 0; index-- {
		n = n.next
	}

	if index > 0 {
		return false
	}

	n.next = &Node{val: val, next: n.next}
	return true
}

func (l *LinkedList) GetValues() []int {
	var out []int
	for n := l.head.next; n != nil; n = n.next {
		out = append(out, n.val)
	}

	return out
}
