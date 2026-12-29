type LinkedList struct {
    data []int
}

func NewLinkedList() *LinkedList {
    return &LinkedList{
        data: []int{},
    }
}

func (ll *LinkedList) Get(index int) int {
    if index < len(ll.data) {
        return ll.data[index]
    }

    return -1
}

func (ll *LinkedList) InsertHead(val int) {
    ll.data = append(ll.data, 0)
    copy(ll.data[0+1:], ll.data[0:])
    ll.data[0] = val
}

func (ll *LinkedList) InsertTail(val int) {
    ll.data = append(ll.data, val)
}

func (ll *LinkedList) Remove(index int) bool {
    if index < len(ll.data) {
        ll.data = append(ll.data[:index], ll.data[index + 1:]...)
        return true
    }

    return false
}

func (ll *LinkedList) GetValues() []int {
    return ll.data
}
