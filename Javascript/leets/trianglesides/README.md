# Triangle sides

Implement `triangleNumber(nums)` in [triangleSides.js](triangleSides.js).
Given an array of non-negative integers, count how many ways you can choose
three distinct indices whose values form the sides of a triangle.

For side lengths `a`, `b`, and `c`, all three inequalities must hold.

- `a + b > c`
- `a + c > b`
- `b + c > a`

Count each set of three indices once. Equal lengths at different indices
count as separate choices. Return `0` when no triangle is possible.

Use sorting and two pointers. Aim for O(n²) time. You may sort the input in place.

## Examples

| Input | Count |
| --- | --- |
| `[2, 2, 3, 4]` | 3 |
| `[1, 2, 3]` | 0 |
| `[0, 3, 4, 5]` | 1 |

In the first example, `[2, 2, 3]` counts once and `[2, 3, 4]` counts twice
because you can choose either `2`. The sides `[2, 2, 4]` fail because
`2 + 2` equals `4` and the inequality is strict.

## Run the tests

From the repository root, run

```sh
node --test "Javascript/leets/triangle sides/triangleSides.js"
```
