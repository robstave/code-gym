# Binary Tree Traversals

Implement four traversals for a binary tree:

- `traverseLevel`: return values grouped by level, from top to bottom and left
  to right within each level.
- `traverseInOrder`: visit the left subtree, root, then right subtree.
- `traversePreOrder`: visit the root, left subtree, then right subtree.
- `traversePostOrder`: visit the left subtree, right subtree, then root.

Each traversal returns no values for an empty tree.

Example input:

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