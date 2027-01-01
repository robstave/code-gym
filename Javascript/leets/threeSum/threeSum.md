# Three Sum with two pointers

Implement `threeSum(nums)` in [threeSum.js](threeSum.js). Given an array of
integers in any order, return every unique triplet of values that sums to zero.

- Use three distinct array indices for each triplet.
- Include each combination of values only once. The order of the triplets and
  the order of values within a triplet can vary.
- Return `[]` if no triplet qualifies.
- Use sorting and two pointers. Aim for O(n²) time. You may sort the input in place.

## Examples

| Input | Expected output |
| --- | --- |
| `[-1, 0, 1, 2, -1, -4]` | `[[-1, -1, 2], [-1, 0, 1]]` |
| `[0, 0, 0, 0]` | `[[0, 0, 0]]` |
| `[0, 1, 1]` | `[]` |

The first example contains two copies of `-1`, so both can appear in one
triplet. Either copy can pair with `0` and `1`, but that combination appears
only once in the output.

## Run the tests

From the repository root, run

```sh
node --test Javascript/leets/threeSum/threeSum.js
```
