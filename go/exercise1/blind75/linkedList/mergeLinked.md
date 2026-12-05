# Merge Two Sorted Linked Lists

**Difficulty:** Easy

Given the heads of two sorted linked lists, merge them into one sorted linked list and return its head. The merged list must reuse the nodes from the input lists.

## Examples

1. `list1 = [1,2,4]`, `list2 = [1,3,5]` → `[1,1,2,3,4,5]`
2. `list1 = []`, `list2 = [1,2]` → `[1,2]`
3. `list1 = []`, `list2 = []` → `[]`

## Constraints

- Each list has a length between 0 and 100.
- `-100 <= Node.val <= 100`

## Approach

Compare the values at the current heads and append the smaller node to the merged list. Advance that input list, then attach the remaining nodes once either list is exhausted.

- **Time:** `O(n + m)`
- **Extra space:** `O(1)`
