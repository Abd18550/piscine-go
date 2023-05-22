package piscine

type NodeI1 struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	if l == nil || l.Next == nil {
		return l
	}

	// Split the list into two halves
	var prev *NodeI
	slow := l
	fast := l

	for fast != nil && fast.Next != nil {
		prev = slow
		slow = slow.Next
		fast = fast.Next.Next
	}

	prev.Next = nil // Splitting the list

	// Recursively sort the two halves
	left := ListSort(l)
	right := ListSort(slow)

	// Merge the sorted halves
	return mergeSortedLists(left, right)
}

func mergeSortedLists(left, right *NodeI) *NodeI {
	// Base cases: if either list is empty
	if left == nil {
		return right
	}
	if right == nil {
		return left
	}

	// Choose the smaller value as the new head
	var result *NodeI
	if left.Data <= right.Data {
		result = left
		result.Next = mergeSortedLists(left.Next, right)
	} else {
		result = right
		result.Next = mergeSortedLists(left, right.Next)
	}

	return result
}
