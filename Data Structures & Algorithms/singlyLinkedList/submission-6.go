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
    if index < 0 {
        return -1
    }

    n := l.head
    for i := 0; i < index && n != nil; i++ {
        n = n.next
    }

    if n == nil {
        return -1
    }
    
    return n.val
}

func (l *LinkedList) InsertHead(val int) {
    n := &Node{val: val, next: l.head}
    l.head = n
}

func (l *LinkedList) InsertTail(val int) {
    curr := &l.head
    for *curr != nil {
        curr = &(*curr).next
    }

    *curr = &Node{val: val}
}

func (l *LinkedList) Insert(index, val int) bool {
    if index < 0 {
        return false
    }

    curr := &l.head
    for i := 0; i < index; i++ {
        if *curr == nil {
            return false
        }

        curr = &(*curr).next
    }

    *curr = &Node{val: val, next: *curr}
    return true
}

func (l *LinkedList) Remove(index int) bool {
    if index < 0 {
        return false
    }

    curr := &l.head
    for i := 0; i < index; i++ {
        if *curr == nil {
            return false
        }

        curr = &(*curr).next
    }

    if *curr == nil {
        return false
    }

    *curr = (*curr).next
    return true
}

func (l *LinkedList) GetValues() []int {
    var out []int

    n := l.head
    for n != nil {
        out = append(out, n.val)
        n = n.next
    }

    return out
}
