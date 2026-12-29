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
	var walk func(n *TreeNode, level int)
	walk = func(n *TreeNode, level int) {
		if n == nil {
			return
		}

		if level == len(out) {
			out = append(out, []int{})
		}

		out[level] = append(out[level], n.Val)
		walk(n.Left, level + 1)
		walk(n.Right, level + 1)
	}

	walk(root, 0)

	return out
}
