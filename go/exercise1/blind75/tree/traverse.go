package utils

import "slices"

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

/*
		```text
		   1
		  / \
		 2   3
		/ \ / \
	   4  5 6  7

```

For the tree represented by `[1,2,3,4,5,6,7]`, the expected results are:

```text
traverseLevel:     [[1],[2,3],[4,5,6,7]]
traverseInOrder:   [4,2,5,1,6,3,7]
traversePreOrder:  [1,2,4,5,3,6,7]
traversePostOrder: [4,5,2,6,7,3,1]
```
*/
func traverseLevel(root *TreeNode) [][]int {

	return make([][]int, 0)
}

func traverseInOrder(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}
	v := []int{root.Val}
	l := traverseInOrder(root.Left)

	r := traverseInOrder(root.Right)

	result := slices.Concat(l, v, r)
	return result

}

// traversePreOrder:  [1,2,4,5,3,6,7]
func traversePreOrder(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}
	v := []int{root.Val}
	l := traversePreOrder(root.Left)

	r := traversePreOrder(root.Right)

	result := slices.Concat(v, l, r)
	return result

}

func traversePostOrder(root *TreeNode) []int {

	if root == nil {
		return []int{}
	}
	v := []int{root.Val}
	l := traversePostOrder(root.Left)

	r := traversePostOrder(root.Right)

	result := slices.Concat(l, r, v)
	return result
}
