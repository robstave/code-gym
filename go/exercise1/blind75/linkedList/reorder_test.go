package utils

import (
	"slices"
	"testing"
)

func TestReorderList(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   []int
	}{
		{
			name:   "even length",
			values: []int{2, 4, 6, 8},
			want:   []int{2, 8, 4, 6},
		},
		{
			name:   "odd length",
			values: []int{2, 4, 6, 8, 10},
			want:   []int{2, 10, 4, 8, 6},
		},
		{
			name:   "seven nodes",
			values: []int{1, 2, 3, 4, 5, 6, 7},
			want:   []int{1, 7, 2, 6, 3, 5, 4},
		},
		{
			name:   "empty list",
			values: []int{},
			want:   []int{},
		},
		{
			name:   "single node",
			values: []int{7},
			want:   []int{7},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := listFromValues(tt.values)
			reorderList(head)

			got := make([]int, 0, len(tt.want))
			for node := head; node != nil; node = node.Next {
				if len(got) >= len(tt.want) {
					t.Fatal("reordered list contains too many nodes or a cycle")
				}
				got = append(got, node.Val)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("reordered values = %v, want %v", got, tt.want)
			}
		})
	}
}

func Example_reorderList() {
	head := listFromValues([]int{1, 2, 3, 4, 5, 6, 7})
	reorderList(head)
	//println("--")
	//printList(head)

	// Output:
	// 1
	// 7
	// 2
	// 6
	// 3
	// 5
	// 4
}

func Example_printList() {
	printList(listFromValues([]int{1, 2, 3}))

	// Output:
	// 1
	// 2
	// 3
}
