/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
type Heap []*ListNode

func (h Heap) Len() int            { return len(h) }
func (h Heap) Less(i, j int) bool  { return h[i].Val < h[j].Val }
func (h Heap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *Heap) Push(x any) { *h = append(*h, x.(*ListNode)) }
func (h *Heap) Pop() any {
	out := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return out
}



func mergeKLists(lists []*ListNode) *ListNode {
    h := &Heap{}
	heap.Init(h)

	for _, v := range lists {
		if v != nil {
			heap.Push(h, v)
		}
	}

	out := &ListNode{}
	tail := out
	for h.Len() > 0 {
		lowest := heap.Pop(h).(*ListNode)
		tail.Next = lowest
		tail = tail.Next

		if lowest.Next != nil {
			heap.Push(h, lowest.Next)
		}
	}

	return out.Next
}
