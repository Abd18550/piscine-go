package piscine

type TreeNode struct {
	left, right *TreeNode
	Data        string
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
	if root == nil {
		return &TreeNode{Data: data}
	}
	if data < root.Data {
		root.left = BTreeInsertData(root.left, data)
	} else {
		root.right = BTreeInsertData(root.right, data)
	}
	return root
}
