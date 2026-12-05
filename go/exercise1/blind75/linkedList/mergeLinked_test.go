package utils

import (
	"slices"
	"testing"
)

func TestMergeTwoLists(t *testing.T) {
	tests := []struct {
		name        string
		list1Values []int
		list2Values []int
		want        []int
	}{
		{
			name:        "exercise example",
			list1Values: []int{1, 2, 4},
			list2Values: []int{1, 3, 5},
			want:        []int{1, 1, 2, 3, 4, 5},
		},
		{
			name:        "first list empty",
			list1Values: []int{},
			list2Values: []int{1, 2},
			want:        []int{1, 2},
		},
		{
			name:        "second list empty",
			list1Values: []int{1, 2},
			list2Values: []int{},
			want:        []int{1, 2},
		},
		{
			name:        "both lists empty",
			list1Values: []int{},
			list2Values: []int{},
			want:        []int{},
		},
		{
			name:        "duplicates and negative values",
			list1Values: []int{-3, 0, 2, 2},
			list2Values: []int{-3, 1, 2},
			want:        []int{-3, -3, 0, 1, 2, 2, 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mergeTwoLists(listFromValues(tt.list1Values), listFromValues(tt.list2Values))
			values := make([]int, 0, len(tt.want))
			for node := got; node != nil; node = node.Next {
				if len(values) >= len(tt.want) {
					t.Fatal("merged list contains too many nodes or a cycle")
				}
				values = append(values, node.Val)
			}
			if !slices.Equal(values, tt.want) {
				t.Errorf("merged values = %v, want %v", values, tt.want)
			}
		})
	}
}

func TestMergeTwoListsReusesInputNodes(t *testing.T) {
	list1First := &ListNode{Val: 1}
	list1Second := &ListNode{Val: 4}
	list1First.Next = list1Second
	list2First := &ListNode{Val: 2}
	list2Second := &ListNode{Val: 3}
	list2First.Next = list2Second

	got := mergeTwoLists(list1First, list2First)
	wantNodes := []*ListNode{list1First, list2First, list2Second, list1Second}
	for i, want := range wantNodes {
		if got != want {
			t.Fatalf("node %d = %p, want original input node %p", i, got, want)
		}
		got = got.Next
	}
	if got != nil {
		t.Fatal("merged list contains unexpected extra nodes")
	}
}
