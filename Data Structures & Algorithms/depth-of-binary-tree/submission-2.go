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

	return max(maxDepth(n.Left), maxDepth(n.Right)) + 1	
}
