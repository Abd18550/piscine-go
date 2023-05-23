package piscine

func BTreeIsBinary(root *TreeNode) bool {
	return isBinarySearchTree(root, nil, nil)
}

func isBinarySearchTree(node *TreeNode, min, max *TreeNode) bool {
	if node == nil {
		return true
	}

	if (min != nil && node.Data <= min.Data) || (max != nil && node.Data >= max.Data) {
		return false
	}

	return isBinarySearchTree(node.Left, min, node) && isBinarySearchTree(node.Right, node, max)
}
