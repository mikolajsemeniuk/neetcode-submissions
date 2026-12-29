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

    for node := head; node != nil; {
        cp := &Node{Val: node.Val, Next: node.Next}
        node.Next = cp
        node = cp.Next
    }

    for node := head; node != nil; node = node.Next.Next {
        if node.Random != nil {
            node.Next.Random = node.Random.Next
        }
    }

    out := head.Next
    for node := head; node != nil; {
        copy := node.Next
        node.Next = copy.Next
        if copy.Next != nil {
            copy.Next = copy.Next.Next
        }

        node = node.Next
    }

    return out
}
