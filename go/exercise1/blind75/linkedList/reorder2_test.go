package utils

import "testing"

func TestReorderList2(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		order  []int
	}{
		{name: "empty", values: []int{}, order: []int{}},
		{name: "one node", values: []int{1}, order: []int{0}},
		{name: "two nodes", values: []int{1, 2}, order: []int{0, 1}},
		{name: "three nodes", values: []int{1, 2, 3}, order: []int{0, 2, 1}},
		{name: "even length", values: []int{2, 4, 6, 8}, order: []int{0, 3, 1, 2}},
		{name: "odd length", values: []int{1, 2, 3, 4, 5, 6, 7}, order: []int{0, 6, 1, 5, 2, 4, 3}},
		{name: "repeated values", values: []int{1, 1, 2, 1, 1}, order: []int{0, 4, 1, 3, 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := listFromValues(tt.values)
			var nodes []*ListNode
			for node := head; node != nil; node = node.Next {
				nodes = append(nodes, node)
			}

			reorderList2(head)

			node := head
			for position, originalIndex := range tt.order {
				if node != nodes[originalIndex] {
					t.Fatalf("node at position %d = %p, want original node %d (%p)",
						position, node, originalIndex, nodes[originalIndex])
				}
				if node.Val != tt.values[originalIndex] {
					t.Errorf("node %d value = %d, want %d", originalIndex, node.Val, tt.values[originalIndex])
				}
				node = node.Next
			}
			if node != nil {
				t.Fatal("reordered list contains extra nodes or a cycle")
			}
		})
	}
}
