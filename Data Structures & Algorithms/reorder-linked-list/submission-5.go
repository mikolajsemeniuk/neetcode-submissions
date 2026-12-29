/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reorderList(head *ListNode) {
    slow, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	second := slow.Next
	slow.Next = nil

	var reversed *ListNode
	for second != nil {
		next := second.Next
		second.Next = reversed
		reversed = second
		second = next
	}

	first := head
	for reversed != nil {
		firstNext := first.Next
		reversedNext := reversed.Next

		first.Next = reversed
		reversed.Next = firstNext

		first = firstNext
		reversed = reversedNext
	}
}
