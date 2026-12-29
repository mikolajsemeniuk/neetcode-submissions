/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseKGroup(head *ListNode, k int) *ListNode {
    if head == nil || k <= 1 {
        return head
    }

    dummy := &ListNode{Next: head}
    groupPrev := dummy

    for {
        kth := groupPrev
        for i := 0; i < k && kth != nil; i++ {
            kth = kth.Next
        }

        if kth == nil {
            break
        }

        groupNext := kth.Next

        // Reverse the group: [groupPrev.Next ... kth]
        prev, curr := groupNext, groupPrev.Next
        for curr != groupNext {
            next := curr.Next
            curr.Next = prev
            prev = curr
            curr = next
        }

        // Reconnect: old first node becomes the tail of the group
        tail := groupPrev.Next
        groupPrev.Next = kth
        groupPrev = tail
    }

    return dummy.Next
}
