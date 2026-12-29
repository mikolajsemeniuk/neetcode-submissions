/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Neighbors []*Node
 * }
 */

func cloneGraph(node *Node) *Node {
    seen := make(map[*Node]*Node)

    var fn func(n *Node) *Node
    fn = func(n *Node) *Node {
        if n == nil {
            return nil
        }

        if v, ok := seen[n]; ok {
            return v
        }

        out := &Node{Val: n.Val}
        seen[n] = out

        for _, v := range n.Neighbors {
            out.Neighbors = append(out.Neighbors, fn(v))
        }

        return out
    }

    return fn(node)
}
