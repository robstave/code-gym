package utils

import "testing"

func TestKthSmallest(t *testing.T) {
	tests := []struct {
		name string
		root *TreeNode
		k    int
		want int
	}{
		{
			name: "first value in a balanced tree",
			root: &TreeNode{
				Val:   3,
				Left:  &TreeNode{Val: 1, Right: &TreeNode{Val: 2}},
				Right: &TreeNode{Val: 4},
			},
			k:    1,
			want: 1,
		},
		{
			name: "middle value in a balanced tree",
			root: &TreeNode{
				Val:   3,
				Left:  &TreeNode{Val: 1, Right: &TreeNode{Val: 2}},
				Right: &TreeNode{Val: 4},
			},
			k:    3,
			want: 3,
		},
		{
			name: "last value in a balanced tree",
			root: &TreeNode{
				Val:   5,
				Left:  &TreeNode{Val: 3, Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 1}}, Right: &TreeNode{Val: 4}},
				Right: &TreeNode{Val: 6},
			},
			k:    6,
			want: 6,
		},
		{
			name: "single-node tree",
			root: &TreeNode{Val: 7},
			k:    1,
			want: 7,
		},
		{
			name: "right-skewed tree",
			root: &TreeNode{Val: 1, Right: &TreeNode{Val: 2, Right: &TreeNode{Val: 3}}},
			k:    2,
			want: 2,
		},
		{
			name: "left-skewed tree",
			root: &TreeNode{Val: 3, Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 1}}},
			k:    2,
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := kthSmallest(tt.root, tt.k); got != tt.want {
				t.Errorf("kthSmallest() = %d, want %d", got, tt.want)
			}
		})
	}
}
