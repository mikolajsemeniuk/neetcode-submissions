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
    n := &Node{d.tail.prev, d.tail, value}
    d.tail.prev.next = n
    d.tail.prev = n
}

func (d *Deque) AppendLeft(value int) {
    n := &Node{d.head, d.head.next, value}
    d.head.next.prev = n
    d.head.next = n
}

func (d *Deque) Pop() int {
    if d.IsEmpty() {
        return -1
    }

    n := d.tail.prev
    n.prev.next = d.tail
    d.tail.prev = n.prev

    return n.value
}

func (d *Deque) PopLeft() int {
    if d.IsEmpty() {
        return -1
    }

    n := d.head.next
    n.next.prev = d.head
    d.head.next = n.next
    
    return n.value
}
