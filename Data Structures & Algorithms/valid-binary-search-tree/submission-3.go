/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isValidBST(root *TreeNode) bool {
    var fn func(root *TreeNode, min, max int) bool
	fn = func(root *TreeNode, min, max int) bool {
		if root == nil {
			return true
		}

		if root.Val <= min || root.Val >= max {
			return false
		}

		left := fn(root.Left, min, root.Val)
		right := fn(root.Right, root.Val, max)

		return left && right
	}

	return fn(root, math.MinInt, math.MaxInt)
}
