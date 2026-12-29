import (
	"unsafe"
)

type DynamicArray struct {
	data     unsafe.Pointer
	size     int
	capacity int
}

const intSize = unsafe.Sizeof(int(0))

func NewDynamicArray(capacity int) *DynamicArray {
	buf := make([]byte, capacity*int(intSize))
	return &DynamicArray{
		data:     unsafe.Pointer(&buf[0]),
		size:     0,
		capacity: capacity,
	}
}

func (a *DynamicArray) ptr(i int) *int {
	return (*int)(unsafe.Add(a.data, uintptr(i)*intSize))
}

func (a *DynamicArray) Get(i int) int {
	return *a.ptr(i)
}

func (a *DynamicArray) Set(i int, n int) {
	*a.ptr(i) = n
}

func (a *DynamicArray) Pushback(n int) {
	if a.size == a.capacity {
		a.resize()
	}

	*a.ptr(a.size) = n
	a.size++
}

func (a *DynamicArray) Popback() int {
	a.size--
	return *a.ptr(a.size)
}

func (a *DynamicArray) resize() {
	capacity := a.capacity * 2
	buffer := make([]byte, capacity*int(intSize))
	data := unsafe.Pointer(&buffer[0])

	for i := 0; i < a.size; i++ {
		current := (*int)(unsafe.Add(a.data, uintptr(i)*intSize))
		updated := (*int)(unsafe.Add(data, uintptr(i)*intSize))
		*updated = *current
	}

	a.data = data
	a.capacity = capacity
}

func (a *DynamicArray) GetSize() int     { return a.size }
func (a *DynamicArray) GetCapacity() int { return a.capacity }