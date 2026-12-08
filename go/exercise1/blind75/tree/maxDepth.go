package utils

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func maxDepth(root *TreeNode) int {

	if root == nil {
		return 0
	}

	d1 := maxDepth(root.Left)

	d2 := maxDepth(root.Right)

	return max(d1, d2) + 1

}
