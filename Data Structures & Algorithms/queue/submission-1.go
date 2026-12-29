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
    
    return &Deque{head: head, tail: tail}
}

func (d *Deque) IsEmpty() bool {
    return d.head.next == d.tail
}

func (d *Deque) Append(value int) {
    last := &Node{prev: d.tail.prev, next: d.tail, value: value}
    d.tail.prev.next = last
    d.tail.prev = last
}

func (d *Deque) AppendLeft(value int) {
    first := &Node{prev: d.head, next: d.head.next, value: value}
    d.head.next.prev = first
    d.head.next = first
}   

func (d *Deque) Pop() int {
    if d.IsEmpty() {
        return -1
    }

    last := d.tail.prev
    last.prev.next = d.tail
    d.tail.prev = last.prev

    return last.value
}

func (d *Deque) PopLeft() int {
    if d.IsEmpty() {
        return -1
    }

    first := d.head.next
    first.next.prev = d.head
    d.head.next = first.next

    return first.value
}
