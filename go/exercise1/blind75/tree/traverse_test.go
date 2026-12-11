package utils

import (
	"slices"
	"testing"
)

func TestTraverseLevel(t *testing.T) {
	tests := []struct {
		name string
		root *TreeNode
		want [][]int
	}{
		{
			name: "empty tree",
			root: nil,
			want: [][]int{},
		},
		{
			name: "single node",
			root: &TreeNode{Val: 1},
			want: [][]int{{1}},
		},
		{
			name: "complete tree",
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
			want: [][]int{{4}, {2, 7}, {1, 3, 6, 9}},
		},
		{
			name: "sparse tree",
			root: &TreeNode{
				Val:  3,
				Left: &TreeNode{Val: 9},
				Right: &TreeNode{
					Val:   20,
					Left:  &TreeNode{Val: 15},
					Right: &TreeNode{Val: 7},
				},
			},
			want: [][]int{{3}, {9, 20}, {15, 7}},
		},
		{
			name: "right-skewed tree",
			root: &TreeNode{
				Val: 1,
				Right: &TreeNode{
					Val:   2,
					Right: &TreeNode{Val: 3},
				},
			},
			want: [][]int{{1}, {2}, {3}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := traverseLevel(tt.root)
			if len(got) != len(tt.want) {
				t.Fatalf("traverseLevel() returned %d levels, want %d", len(got), len(tt.want))
			}
			for level := range tt.want {
				if !slices.Equal(got[level], tt.want[level]) {
					t.Errorf("traverseLevel() level %d = %v, want %v", level, got[level], tt.want[level])
				}
			}
		})
	}
}

func TestDepthFirstTraversals(t *testing.T) {
	tests := []struct {
		name      string
		root      *TreeNode
		inOrder   []int
		preOrder  []int
		postOrder []int
	}{
		{name: "empty tree"},
		/*
			{
				name:      "single node",
				root:      &TreeNode{Val: 1},
				inOrder:   []int{1},
				preOrder:  []int{1},
				postOrder: []int{1},
			},
		*/
		{
			name:      "complete tree",
			root:      traversalExampleTree(),
			inOrder:   []int{4, 2, 5, 1, 6, 3, 7},
			preOrder:  []int{1, 2, 4, 5, 3, 6, 7},
			postOrder: []int{4, 5, 2, 6, 7, 3, 1},
		},
		{
			name: "sparse tree",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val:   2,
					Right: &TreeNode{Val: 4},
				},
				Right: &TreeNode{
					Val:  3,
					Left: &TreeNode{Val: 5},
				},
			},
			inOrder:   []int{2, 4, 1, 5, 3},
			preOrder:  []int{1, 2, 4, 3, 5},
			postOrder: []int{4, 2, 5, 3, 1},
		},
		{
			name: "left-skewed tree",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val:  2,
					Left: &TreeNode{Val: 3},
				},
			},
			inOrder:   []int{3, 2, 1},
			preOrder:  []int{1, 2, 3},
			postOrder: []int{3, 2, 1},
		},
		{
			name: "right-skewed tree",
			root: &TreeNode{
				Val: 1,
				Right: &TreeNode{
					Val:   2,
					Right: &TreeNode{Val: 3},
				},
			},
			inOrder:   []int{1, 2, 3},
			preOrder:  []int{1, 2, 3},
			postOrder: []int{3, 2, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := traverseInOrder(tt.root); !slices.Equal(got, tt.inOrder) {
				t.Errorf("traverseInOrder() = %v, want %v", got, tt.inOrder)
			}
			if got := traversePreOrder(tt.root); !slices.Equal(got, tt.preOrder) {
				t.Errorf("traversePreOrder() = %v, want %v", got, tt.preOrder)
			}
			if got := traversePostOrder(tt.root); !slices.Equal(got, tt.postOrder) {
				t.Errorf("traversePostOrder() = %v, want %v", got, tt.postOrder)
			}
		})
	}
}

func traversalExampleTree() *TreeNode {
	return &TreeNode{
		Val: 1,
		Left: &TreeNode{
			Val:   2,
			Left:  &TreeNode{Val: 4},
			Right: &TreeNode{Val: 5},
		},
		Right: &TreeNode{
			Val:   3,
			Left:  &TreeNode{Val: 6},
			Right: &TreeNode{Val: 7},
		},
	}
}
