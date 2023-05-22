package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
	// Handle base cases
	if n1 == nil {
		return n2
	}
	if n2 == nil {
		return n1
	}

	// Initialize the result list
	var result *NodeI

	// Set the head of the result list
	if n1.Data <= n2.Data {
		result = n1
		n1 = n1.Next
	} else {
		result = n2
		n2 = n2.Next
	}

	// Pointer to track the current node in the result list
	current := result

	// Merge the remaining nodes from both lists
	for n1 != nil && n2 != nil {
		if n1.Data <= n2.Data {
			current.Next = n1
			n1 = n1.Next
		} else {
			current.Next = n2
			n2 = n2.Next
		}
		current = current.Next
	}

	// Attach the remaining nodes, if any
	if n1 != nil {
		current.Next = n1
	} else if n2 != nil {
		current.Next = n2
	}

	return result
}
