package piscine

type NodeL1 struct {
	Data interface{}
	Next *NodeL
}

type List1 struct {
	Head *NodeL
	Tail *NodeL
}

func ListRemoveIf(l *List, data_ref interface{}) {
	current := l.Head
	var prev *NodeL

	for current != nil {
		if current.Data == data_ref {
			if prev == nil {
				l.Head = current.Next
			} else {
				prev.Next = current.Next
			}

			if current.Next == nil {
				l.Tail = prev
			}
		} else {
			prev = current
		}

		current = current.Next
	}
}
