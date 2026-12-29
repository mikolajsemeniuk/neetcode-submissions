/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isValidBST(root *TreeNode) bool {
    var fn func(n *TreeNode, min, max int) bool
	fn = func(n *TreeNode, min, max int) bool {
		if n == nil {
			return true
		}

		if n.Val <= min || n.Val >= max {
			return false
		} 

		left := fn(n.Left, min, n.Val)
		right := fn(n.Right, n.Val, max)
		return left && right
	}

	return fn(root, math.MinInt, math.MaxInt)
}
