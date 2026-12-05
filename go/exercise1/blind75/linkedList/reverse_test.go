package utils

import (
	"fmt"
	"slices"
	"testing"
)

func TestReverseList(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   []int
	}{
		{name: "exercise example", values: []int{0, 1, 2, 3}, want: []int{3, 2, 1, 0}},
		{name: "empty list", values: []int{}, want: []int{}},
		{name: "single node", values: []int{7}, want: []int{7}},
		{name: "two nodes", values: []int{1, 2}, want: []int{2, 1}},
		{name: "repeated values", values: []int{1, 2, 1, 2}, want: []int{2, 1, 2, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := listFromValues(tt.values)
			got := reverseList(head)
			values := make([]int, 0, len(tt.want))
			for node := got; node != nil; node = node.Next {
				if len(values) >= len(tt.want) {
					t.Fatal("reversed list contains too many nodes or a cycle")
				}
				values = append(values, node.Val)
			}
			if !slices.Equal(values, tt.want) {
				t.Errorf("reversed values = %v, want %v", values, tt.want)
			}
		})
	}
}

func listFromValues(values []int) *ListNode {
	var head, tail *ListNode
	for _, value := range values {
		node := &ListNode{Val: value}
		if head == nil {
			head = node
		} else {
			tail.Next = node
		}
		tail = node
	}
	return head
}

func Example_reverseList() {
	head := listFromValues([]int{0, 1, 2, 3})
	for node := reverseList(head); node != nil; node = node.Next {
		fmt.Println(node.Val)
	}

	// Output:
	// 3
	// 2
	// 1
	// 0
}