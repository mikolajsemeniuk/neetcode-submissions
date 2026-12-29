type Deque struct {
    data []int
}


func NewDeque() *Deque {
    return &Deque{
        data: []int{},
    }
}

func (d *Deque) IsEmpty() bool {
    return len(d.data) == 0
}

func (d *Deque) Append(value int) {
    d.data = append(d.data, value)
}

func (d *Deque) AppendLeft(value int) {
    d.data = append([]int{value}, d.data...)
}

func (d *Deque) Pop() int {
    if len(d.data) == 0 {
        return -1
    }

    last := d.data[len(d.data) - 1]
    d.data = d.data[:len(d.data) - 1]
    return last
}

func (d *Deque) PopLeft() int {
    if len(d.data) == 0 {
        return -1
    }

    index := 0
    first := d.data[index]
    d.data = append(d.data[:index], d.data[index + 1:]...)
    return first
}
