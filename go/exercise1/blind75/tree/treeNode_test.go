package utils

import "testing"

func TestTreeNodeString(t *testing.T) {
	tests := []struct {
		name string
		root *TreeNode
		want string
	}{
		{name: "nil tree", root: nil, want: "<nil>"},
		{name: "single node", root: &TreeNode{Val: 5}, want: "5"},
		{
			name: "tree with both subtrees",
			root: &TreeNode{
				Val: 4,
				Left: &TreeNode{
					Val:   2,
					Left:  &TreeNode{Val: 1},
					Right: &TreeNode{Val: 3},
				},
				Right: &TreeNode{
					Val:   7,
					Left:  &TreeNode{Val: 6},
					Right: &TreeNode{Val: 9},
				},
			},
			want: "4\n|-- 2\n|   |-- 1\n|   `-- 3\n`-- 7\n    |-- 6\n    `-- 9",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.root.String(); got != tt.want {
				t.Errorf("TreeNode.String() = %q, want %q", got, tt.want)
			}
		})
	}
}
