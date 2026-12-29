import "slices"

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func buildTree(preorder []int, inorder []int) *TreeNode {
	if len(preorder) == 0 {
		return nil
	}

	out := &TreeNode{}
	out.Val = preorder[0]
	mid := slices.IndexFunc(inorder, func(v int) bool { return v == out.Val })
	out.Left = buildTree(preorder[1:mid+1], inorder[:mid])
	out.Right = buildTree(preorder[mid+1:], inorder[mid+1:])

	return out
}

