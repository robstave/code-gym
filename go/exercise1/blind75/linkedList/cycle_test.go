package utils

import "testing"

func TestHasCycle(t *testing.T) {
	tests := []struct {
		name            string
		values          []int
		cycleStartIndex int
		want            bool
	}{
		{name: "empty list", cycleStartIndex: -1, want: false},
		{name: "single node without cycle", values: []int{1}, cycleStartIndex: -1, want: false},
		{name: "single node self-cycle", values: []int{1}, cycleStartIndex: 0, want: true},
		{name: "multiple nodes without cycle", values: []int{1, 2, 3}, cycleStartIndex: -1, want: false},
		{name: "cycle to head", values: []int{1, 2, 3}, cycleStartIndex: 0, want: true},
		{name: "cycle to middle", values: []int{1, 2, 3, 4}, cycleStartIndex: 1, want: true},
		{name: "repeated values without cycle", values: []int{1, 2, 1}, cycleStartIndex: -1, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := listFromValues(tt.values)
			if tt.cycleStartIndex >= 0 {
				nodes := make([]*ListNode, 0, len(tt.values))
				for node := head; node != nil; node = node.Next {
					nodes = append(nodes, node)
				}
				nodes[len(nodes)-1].Next = nodes[tt.cycleStartIndex]
			}

			if got := hasCycle(head); got != tt.want {
				t.Errorf("hasCycle() = %t, want %t", got, tt.want)
			}
		})
	}
}
