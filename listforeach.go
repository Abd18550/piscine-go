package piscine

func Add2_node(l *List) {
	current := l.Head

	for current != nil {
		if val, ok := current.Data.(int); ok {
			current.Data = val + 2
		}

		current = current.Next
	}
}

func Subtract3_node(l *List) {
	current := l.Head

	for current != nil {
		if val, ok := current.Data.(int); ok {
			current.Data = val - 3
		}

		current = current.Next
	}
}
