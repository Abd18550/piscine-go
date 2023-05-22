package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	newNode := &NodeI{Data: data_ref}

	// If the list is empty or the new node should be inserted at the head
	if l == nil || data_ref < l.Data {
		newNode.Next = l
		return newNode
	}

	// Find the appropriate position to insert the new node
	current := l
	for current.Next != nil && data_ref > current.Next.Data {
		current = current.Next
	}

	// Insert the new node
	newNode.Next = current.Next
	current.Next = newNode

	return l
}
