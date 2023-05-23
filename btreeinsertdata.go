package piscine

type TreeNode struct {
	left, right *TreeNode
	data        string
}

func BTreeInsertData(root *TreeNode, elem string) *TreeNode {
	if root == nil {
		return &TreeNode{data: elem}
	}
	if elem < root.data {
		root.left = BTreeInsertData(root.left, elem)
	} else {
		root.right = BTreeInsertData(root.right, elem)
	}
	return root
}
