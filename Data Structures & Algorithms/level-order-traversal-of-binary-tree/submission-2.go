/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func levelOrder(root *TreeNode) [][]int {
    var out [][]int
	var fn func(n *TreeNode, level int)
	fn = func(n *TreeNode, level int) {
		if n == nil {
			return
		}

		if level == len(out) {
			out = append(out, []int{})
		}

		out[level] = append(out[level], n.Val)
		fn(n.Left, level + 1)
		fn(n.Right, level + 1)
	}

	fn(root, 0)

	return out
}
