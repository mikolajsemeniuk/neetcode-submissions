/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func invertTree(n *TreeNode) *TreeNode {
    if n == nil {
		return n
	}

	n.Left, n.Right = n.Right, n.Left

	invertTree(n.Left)
	invertTree(n.Right)

	return n
}
