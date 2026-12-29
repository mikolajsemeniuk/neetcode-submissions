/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func goodNodes(root *TreeNode) int {
    var fn func(n *TreeNode, best int) int
    fn = func(n *TreeNode, best int) int {
        if n == nil {
            return 0
        }

        var count int
        if n.Val >= best {
            count = 1
            best = n.Val
        }

        return count + fn(n.Left, best) + fn(n.Right, best)
    }

    return fn(root, root.Val)
}
