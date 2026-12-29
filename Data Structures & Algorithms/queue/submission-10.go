type Deque struct {
	head *Node
	tail *Node
}

type Node struct {
	prev *Node
	next *Node
	value int
}

func NewDeque() *Deque {
	head := &Node{}
	tail := &Node{prev: head}
	head.next = tail

	return &Deque{head, tail}
}

func (d *Deque) IsEmpty() bool {
	return d.head.next == d.tail
}

func (d *Deque) Append(value int) {
	n := &Node{prev: d.tail.prev, next: d.tail, value: value}
	d.tail.prev.next = n
	d.tail.prev = n
}

func (d *Deque) AppendLeft(value int) {
	n := &Node{prev: d.head, next: d.head.next, value: value}
	d.head.next.prev = n
	d.head.next = n
}

func (d *Deque) Pop() int {
	if d.IsEmpty() {
		return -1
	}

	out := d.tail.prev
	out.prev.next = d.tail
	d.tail.prev = out.prev

	return out.value
}

func (d *Deque) PopLeft() int {
	if d.IsEmpty() {
		return -1
	}

	out := d.head.next
	out.next.prev = d.head
	d.head.next = out.next

	return out.value
}
