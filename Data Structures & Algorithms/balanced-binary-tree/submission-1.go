/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isBalanced(root *TreeNode) bool {
    return height(root) != -1
}

func height(n *TreeNode) int {
    if n == nil {
        return 0
    }

    left := height(n.Left)
    if left == -1 {
        return -1
    }

    right := height(n.Right)
    if right == -1 {
        return -1
    }

    if left - right > 1 || right - left > 1 {
        return -1
    }

    return max(left, right) + 1
}
