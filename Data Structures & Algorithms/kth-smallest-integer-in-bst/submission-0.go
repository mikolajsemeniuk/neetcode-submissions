/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func kthSmallest(root *TreeNode, k int) int {
    count, out := 0, -1
	var fn func(n *TreeNode)
	fn = func(n *TreeNode) {
		if n == nil || count >= k {
			return
		}

		fn(n.Left)
		count++
		
		if count == k {
			out = n.Val
			return
		}

		fn(n.Right)
	}

	fn(root)

	return out
}
