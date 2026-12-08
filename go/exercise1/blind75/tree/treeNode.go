package utils

import (
	"strconv"
	"strings"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func (root *TreeNode) String() string {
	if root == nil {
		return "<nil>"
	}

	var builder strings.Builder
	builder.WriteString(strconv.Itoa(root.Val))
	appendTree(&builder, root.Left, "", false)
	appendTree(&builder, root.Right, "", true)
	return builder.String()
}

func appendTree(builder *strings.Builder, node *TreeNode, prefix string, isRight bool) {
	if node == nil {
		return
	}

	builder.WriteByte('\n')
	builder.WriteString(prefix)
	if isRight {
		builder.WriteString("`-- ")
	} else {
		builder.WriteString("|-- ")
	}
	builder.WriteString(strconv.Itoa(node.Val))

	childPrefix := prefix + "|   "
	if isRight {
		childPrefix = prefix + "    "
	}

	appendTree(builder, node.Left, childPrefix, false)
	appendTree(builder, node.Right, childPrefix, true)
}
