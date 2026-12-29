/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func maxDepth(n *TreeNode) int {
    if n == nil {
		return 0
	}

	left := maxDepth(n.Left)
	right := maxDepth(n.Right)
	return max(left, right) + 1
}
