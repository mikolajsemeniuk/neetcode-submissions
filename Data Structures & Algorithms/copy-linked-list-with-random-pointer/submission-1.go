/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Next *Node
 *     Random *Node
 * }
 */

func copyRandomList(head *Node) *Node {
    if head == nil {
        return nil
    }

    for n := head; n != nil; {
        cp := &Node{Val: n.Val, Next: n.Next}
        n.Next = cp
        n = cp.Next
    }

    for n := head; n != nil; n = n.Next.Next {
        if n.Random != nil {
            n.Next.Random = n.Random.Next
        }
    }

    out := head.Next
    for n := head; n != nil; {
        cp := n.Next
        n.Next = cp.Next
        if cp.Next != nil {
            cp.Next = cp.Next.Next
        }

        n = n.Next
    }

    return out
}
