type DynamicArray struct {
    data []int
}

func NewDynamicArray(capacity int) *DynamicArray {
    return &DynamicArray{
        data: make([]int, 0, capacity),
    }
}

func (da *DynamicArray) Get(i int) int {
    return da.data[i]
}

func (da *DynamicArray) Set(i int, n int) {
    da.data[i] = n
}

func (da *DynamicArray) Pushback(n int) {
    da.data = append(da.data, n)
}

func (da *DynamicArray) Popback() int {
    last := da.data[len(da.data) - 1]
    da.data = da.data[:len(da.data) - 1]
    return last
}

func (da *DynamicArray) resize() {
    x := cap(da.data) * 2
    if x == 0 {
        x = 1
    }

    y := make([]int, len(da.data), x)
    copy(y, da.data)
    da.data = y
}

func (da *DynamicArray) GetSize() int {
    return len(da.data)
}

func (da *DynamicArray) GetCapacity() int {
    return cap(da.data)   
}
