package utils

/*
```text
		   1
		  / \
		 2   3
		/ \ / \
	   4  5 6  7

```
*/

func kthSmallest(root *TreeNode, k int) int {
	result := 0
	var visit func(*TreeNode) bool
	visit = func(node *TreeNode) bool {
		if node == nil {
			return false
		}

		if visit(node.Left) {
			return true
		}

		// in order
		k--
		if k == 0 {
			result = node.Val
			return true
		}
		return visit(node.Right)
	}

	visit(root)
	return result
}
