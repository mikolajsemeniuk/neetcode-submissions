/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func goodNodes(root *TreeNode) int {
    var fn func(n *TreeNode, maxSoFar int) int
    fn = func(n *TreeNode, maxSoFar int) int {
        if n == nil {
            return 0
        }
        
		var count int
        if n.Val >= maxSoFar {
            count = 1
            maxSoFar = n.Val
        }

        return count + fn(n.Left, maxSoFar) + fn(n.Right, maxSoFar)
    }

    return fn(root, root.Val)
}
