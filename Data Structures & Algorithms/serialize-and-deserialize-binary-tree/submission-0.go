/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

type Codec struct {
}
 
func Constructor() Codec {
	return Codec{}
}

func (c *Codec) serialize(root *TreeNode) string {
	var b strings.Builder
 
	var fn func(n *TreeNode)
	fn = func(n *TreeNode) {
		if n == nil {
			b.WriteString("#,")
			return
		}

		b.WriteString(strconv.Itoa(n.Val))
		b.WriteString(",")
		fn(n.Left)
		fn(n.Right)
	}
 
	fn(root)

	return b.String()
}

func (c *Codec) deserialize(data string) *TreeNode {
	values := strings.Split(data, ",")
	var key int
 
	var fn func() *TreeNode
	fn = func() *TreeNode {
		if key >= len(values) || values[key] == "#" {
			key++
			return nil
		}
		
		val, _ := strconv.Atoi(values[key])
		key++
 
		out := &TreeNode{Val: val}
		out.Left = fn()
		out.Right = fn()
		return out
	}
 
	return fn()
}
