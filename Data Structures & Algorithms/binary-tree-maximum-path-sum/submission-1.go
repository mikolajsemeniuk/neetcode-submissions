/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func maxPathSum(root *TreeNode) int {
    out := root.Val

    var fn func(n *TreeNode) int
    fn = func(n *TreeNode) int {
        if n == nil {
            return 0
        }

        left := max(0, fn(n.Left))
        right := max(0, fn(n.Right))

        path := n.Val + left + right
        out = max(out, path)

        return n.Val + max(left, right)
    }

    fn(root)

    return out
}
