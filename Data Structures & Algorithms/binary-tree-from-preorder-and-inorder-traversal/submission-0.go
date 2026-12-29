/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func buildTree(preorder []int, inorder []int) *TreeNode {
    keys := make(map[int]int, len(inorder))
    for i, val := range inorder {
        keys[val] = i
    }

    var key int
    var build func(left, right int) *TreeNode
    build = func(left, right int) *TreeNode {
        if left > right {
            return nil
        }

        val := preorder[key]
        key++

        root := &TreeNode{Val: val}
        mid := keys[val]

        root.Left = build(left, mid-1)
        root.Right = build(mid+1, right)

        return root
    }

    return build(0, len(inorder)-1)
}
