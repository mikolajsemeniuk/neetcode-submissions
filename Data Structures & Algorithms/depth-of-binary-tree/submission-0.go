/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func maxDepth(root *TreeNode) int {
    var out int
	var fn func(n *TreeNode) int
	fn = func(n *TreeNode) int {
		if n == nil {
			return 0
		}

		left := fn(n.Left)
		right := fn(n.Right)
		out = max(left, right) + 1

		return out
	}

	fn(root)

	return out
}
