package utils

import (
	"slices"
	"testing"
)

func TestRemoveNthFromEnd(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		n      int
		want   []int
	}{
		{name: "remove middle node big", values: []int{1, 2, 3, 4, 5, 6, 7}, n: 3, want: []int{1, 2, 3, 4, 6, 7}},
		{name: "remove middle node", values: []int{1, 2, 3, 4}, n: 2, want: []int{1, 2, 4}},
		{name: "remove only node", values: []int{5}, n: 1, want: []int{}},
		{name: "remove head", values: []int{1, 2}, n: 2, want: []int{2}},
		{name: "remove tail", values: []int{1, 2, 3}, n: 1, want: []int{1, 2}},
		{name: "remove middle from odd length list", values: []int{1, 2, 3, 4, 5}, n: 3, want: []int{1, 2, 4, 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := listFromValues(tt.values)
			gotHead := removeNthFromEnd(head, tt.n)

			got := make([]int, 0, len(tt.want))
			for node := gotHead; node != nil; node = node.Next {
				if len(got) >= len(tt.want) {
					t.Fatal("result contains too many nodes or a cycle")
				}
				got = append(got, node.Val)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("removed values = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRemoveNthFromEnd2(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		n      int
		want   []int
	}{
		{name: "remove middle node big", values: []int{1, 2, 3, 4, 5, 6, 7}, n: 3, want: []int{1, 2, 3, 4, 6, 7}},
		{name: "remove middle node", values: []int{1, 2, 3, 4}, n: 2, want: []int{1, 2, 4}},
		{name: "remove only node", values: []int{5}, n: 1, want: []int{}},
		{name: "remove head", values: []int{1, 2}, n: 2, want: []int{2}},
		{name: "remove tail", values: []int{1, 2, 3}, n: 1, want: []int{1, 2}},
		{name: "remove middle from odd length list", values: []int{1, 2, 3, 4, 5}, n: 3, want: []int{1, 2, 4, 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := listFromValues(tt.values)
			gotHead := removeNthFromEnd2(head, tt.n)

			got := make([]int, 0, len(tt.want))
			for node := gotHead; node != nil; node = node.Next {
				if len(got) >= len(tt.want) {
					t.Fatal("result contains too many nodes or a cycle")
				}
				got = append(got, node.Val)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("removed values = %v, want %v", got, tt.want)
			}
		})
	}
}
