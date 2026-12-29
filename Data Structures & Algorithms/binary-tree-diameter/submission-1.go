/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func diameterOfBinaryTree(root *TreeNode) int {
    var out int
    var fn func(n *TreeNode) int
    fn = func(n *TreeNode) int {
        if n == nil {
            return 0
        }

        left := fn(n.Left)
        right := fn(n.Right)
        out = max(out, left + right)

        return max(left, right) + 1
    }

    fn(root)
    return out
}
