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

    var fn func(node *TreeNode) int
    fn = func(node *TreeNode) int {
        if node == nil {
            return 0
        }

        left := max(0, fn(node.Left))
        right := max(0, fn(node.Right))

        path := node.Val + left + right
        out = max(out, path)

        return node.Val + max(left, right)
    }

    fn(root)

    return out
}
