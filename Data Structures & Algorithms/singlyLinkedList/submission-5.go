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

func (ll *LinkedList) Get(index int) int {
    if index < 0 {
        return -1
    }

    n := ll.head
    for i := 0; i < index; i++ {
        if n == nil {
            return -1
        }

        n = n.next
    }

    if n == nil {
        return -1
    }

    return n.val
}

func (ll *LinkedList) InsertHead(val int) {
    n := &Node{val: val, next: ll.head}
    ll.head = n
}

func (ll *LinkedList) InsertTail(val int) {
    n := &Node{val: val}

    if ll.head == nil {
        ll.head = n
        return
    }

    h := ll.head
    for h.next != nil {
        h = h.next
    }

    h.next = n
}

func (ll *LinkedList) Insert(index, val int) bool {
    if index < 0 {
        return false
    }
    
    if index == 0 {
        ll.head = &Node{val: val, next: ll.head}
        return true
    }
    
    n := ll.head
    for i := 0; i < index-1; i++ {
        if n == nil {
            return false
        }
        
        n = n.next
    }
    
    if n == nil {
        return false
    }

    n.next = &Node{val: val, next: n.next}
    return true
}

func (ll *LinkedList) Remove(index int) bool {
    if index < 0 || ll.head == nil {
        return false
    }
    
    if index == 0 {
        ll.head = ll.head.next
        return true
    }
    
    n := ll.head
    for i := 0; i < index-1; i++ {
        if n.next == nil {
            return false
        }
        n = n.next
    }

    if n.next == nil {
        return false
    }

    n.next = n.next.next
    return true
}

func (ll *LinkedList) GetValues() []int {
    var out []int

    n := ll.head
    for n != nil {
        out = append(out, n.val)
        n = n.next
    }

    return out
}
