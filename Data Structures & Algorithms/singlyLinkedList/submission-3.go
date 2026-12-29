type Node struct {
    value int
    next  *Node
}

type LinkedList struct {
    head *Node
}

func NewLinkedList() *LinkedList {
    return &LinkedList{head: nil}
}

// Get wartość na indeksie
func (ll *LinkedList) Get(index int) int {
    if index < 0 {
        return -1
    }
    
    current := ll.head
    for i := 0; i < index; i++ {
        if current == nil {
            return -1
        }
        current = current.next
    }
    
    if current == nil {
        return -1
    }
    
    return current.value
}

// Wstaw na początek
func (ll *LinkedList) InsertHead(val int) {
    newNode := &Node{value: val, next: ll.head}
    ll.head = newNode
}

// Wstaw na koniec
func (ll *LinkedList) InsertTail(val int) {
    newNode := &Node{value: val}
    
    if ll.head == nil {
        ll.head = newNode
        return
    }
    
    current := ll.head
    for current.next != nil {
        current = current.next
    }
    
    current.next = newNode
}

// Usuń na indeksie
func (ll *LinkedList) Remove(index int) bool {
    if index < 0 || ll.head == nil {
        return false
    }
    
    // Usuwanie head
    if index == 0 {
        ll.head = ll.head.next
        return true
    }
    
    // Szukaj przed węzłem do usunięcia
    current := ll.head
    for i := 0; i < index-1; i++ {
        if current == nil || current.next == nil {
            return false
        }
        current = current.next
    }
    
    if current.next == nil {
        return false
    }
    
    current.next = current.next.next
    return true
}

// Zwróć wszystkie wartości
func (ll *LinkedList) GetValues() []int {
    var result []int
    
    current := ll.head
    for current != nil {
        result = append(result, current.value)
        current = current.next
    }
    
    return result
}