package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

func ListAt(head *NodeL, pos int) *NodeL {
	if head == nil || pos < 0 {
		return nil
	}

	current := head
	for i := 0; i < pos; i++ {
		if current.Next == nil {
			return nil
		}
		current = current.Next
	}

	return current
}
