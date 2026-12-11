package utils

import "testing"

func TestIsSameTree(t *testing.T) {
	tests := []struct {
		name string
		p    *TreeNode
		q    *TreeNode
		want bool
	}{
		{
			name: "both trees are empty",
			p:    nil,
			q:    nil,
			want: true,
		},
		{
			name: "identical single-node trees",
			p:    &TreeNode{Val: 1},
			q:    &TreeNode{Val: 1},
			want: true,
		},
		{
			name: "identical trees with children",
			p: &TreeNode{
				Val:   1,
				Left:  &TreeNode{Val: 2},
				Right: &TreeNode{Val: 3},
			},
			q: &TreeNode{
				Val:   1,
				Left:  &TreeNode{Val: 2},
				Right: &TreeNode{Val: 3},
			},
			want: true,
		},
		{
			name: "different root values",
			p:    &TreeNode{Val: 1},
			q:    &TreeNode{Val: 2},
			want: false,
		},
		{
			name: "different child values",
			p: &TreeNode{
				Val:  1,
				Left: &TreeNode{Val: 2},
			},
			q: &TreeNode{
				Val:  1,
				Left: &TreeNode{Val: 3},
			},
			want: false,
		},
		{
			name: "different structures",
			p: &TreeNode{
				Val:  1,
				Left: &TreeNode{Val: 2},
			},
			q: &TreeNode{
				Val:   1,
				Right: &TreeNode{Val: 2},
			},
			want: false,
		},
		{
			name: "first tree is empty",
			p:    nil,
			q:    &TreeNode{Val: 1},
			want: false,
		},
		{
			name: "second tree is empty",
			p:    &TreeNode{Val: 1},
			q:    nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isSameTree(tt.p, tt.q); got != tt.want {
				t.Errorf("isSameTree() = %t, want %t", got, tt.want)
			}
		})
	}
}
