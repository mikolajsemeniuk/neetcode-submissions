/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func lowestCommonAncestor(n *TreeNode, p *TreeNode, q *TreeNode) *TreeNode {
    if n == nil || p.Val == n.Val || q.Val == n.Val {
		return n
	}

	left := lowestCommonAncestor(n.Left, p, q)
	right := lowestCommonAncestor(n.Right, p, q)
	if left != nil && right != nil {
		return n
	}

	if left != nil {
		return left
	}

	return right
}
