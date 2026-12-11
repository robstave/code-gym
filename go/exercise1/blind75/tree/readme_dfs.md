# Depth-first search

Depth-first search (DFS) explores a branch before returning to explore another.
For a binary tree, we can recursively visit the left and right subtrees. An empty
subtree (`nil`) is the base case: there is nothing to visit.

Consider the tree in [traverse.go](traverse.go):

```text
       1
      / \
     2   3
    / \ / \
   4  5 6  7
```

In the examples below, "visit" means record or process the node's value. The
three traversals differ in **when** they visit a node relative to its children:

| Traversal | Order at each node | Result |
| --- | --- | --- |
| Pre-order | Node, left, right | `1, 2, 4, 5, 3, 6, 7` |
| In-order | Left, node, right | `4, 2, 5, 1, 6, 3, 7` |
| Post-order | Left, right, node | `4, 5, 2, 6, 7, 3, 1` |

For example, at node `2`, pre-order visits `2` before `4` and `5`; in-order
visits it between `4` and `5`; and post-order visits it after both.

## Recursive shape

Each traversal has the same structure. Move `visit(node)` to the appropriate
position to choose the order:

```text
walk(node):
    if node is nil:
        return

    visit(node)       // pre-order
    walk(node.left)
    visit(node)       // in-order
    walk(node.right)
    visit(node)       // post-order
```

Choose **one** of the three visit positions for a traversal, not all three.
See [traverse.go](traverse.go) for Go functions that return the values.

## When each order helps

- **Pre-order** processes a parent before its children, useful when copying or
  serializing a tree.
- **In-order** visits a binary search tree's values in ascending order. This
  is why [kthSmallest](kthsmallest.go) uses it and stops after the kth visit.
  An arbitrary binary tree, including the example above, is not necessarily a
  binary search tree, so its in-order values need not be sorted.
- **Post-order** processes children before their parent, useful when a parent
  depends on results computed for its subtrees, such as calculating depth.

A traversal that processes each node once takes O(n) time for `n` nodes and
uses O(h) call-stack space for tree height `h`. A skewed tree can have height
O(n); a balanced tree has height O(log n). Individual implementations that
copy slices, such as those in [traverse.go](traverse.go), can require additional
time and space.
