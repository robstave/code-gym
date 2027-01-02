# Sort Colors

**Medium** · Inspired by [LeetCode Sort Colors](https://leetcode.com/problems/sort-colors/)

Implement `sortColors(nums)` in [sortColors.js](sortColors.js). Each integer
in `nums` represents a color.

- `0` is red.
- `1` is white.
- `2` is blue.

Group the colors in the original array so all reds come first, followed by
whites, then blues. Keep the same number of each color. The array can be
empty or contain any combination of the three colors.

Modify `nums` in place without using the built-in sort function. The tests
inspect `nums` after the call, so you can leave the return value undefined.

## Examples

| Before | After |
| --- | --- |
| `[2, 0, 2, 1, 1, 0]` | `[0, 0, 1, 1, 2, 2]` |
| `[2, 0, 1]` | `[0, 1, 2]` |
| `[1, 1, 1]` | `[1, 1, 1]` |

## Follow-up

Can you finish in one pass using O(1) extra space?

## Run the tests

From the repository root, run

```sh
node --test Javascript/leets/sortColors/sortColors.js
```
