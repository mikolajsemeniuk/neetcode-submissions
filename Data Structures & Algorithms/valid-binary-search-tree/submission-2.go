/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isValidBST(root *TreeNode) bool {
    var fn func(n *TreeNode, min, max *int) bool
	fn = func(n *TreeNode, min, max *int) bool {
		if n == nil {
			return true
		}

		if min != nil && n.Val <= *min {
            return false
        }
		
        if max != nil && n.Val >= *max {
            return false
        }

		return fn(n.Left, min, &n.Val) && fn(n.Right, &n.Val, max)
	}

	return fn(root, nil, nil)
}
