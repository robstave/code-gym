# Binary tree exercises

This directory contains Go exercises using `TreeNode`, a node with a value and
left and right children.

- [Depth-first search](readme_dfs.md): how pre-order, in-order, and post-order
  traversal work.
- [Traversal](traverse.go): depth-first traversals and a level-order exercise.
- [Kth smallest](kthsmallest.go): find a value in a binary search tree.
- [Maximum depth](maxDepth.go), [invert](invert.go), and
  [same tree](same.go): other tree exercises.
- [TreeNode](treeNode.go): the shared node type and tree formatting.

Run the tests from this directory with `go test`. Some exercises may still be
in progress, so their tests may fail until they are implemented. To run only
the depth-first traversal tests, use `go test -run '^TestDepthFirstTraversals$'`.
