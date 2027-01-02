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

## Solution overview

Think of Three Sum as **Two Sum on a sorted array**. Pick the first value
with `i`, then search for two values that add up to `-nums[i]`.

1. Sort numerically with `nums.sort((a, b) => a - b)`.
2. Pick `nums[i]` while at least two elements remain to its right. Stop if
   `nums[i] > 0` because every remaining value is positive too. Skip any
   `i` where the value matches the previous one. The earlier search already
   covered every pair available to this one.
3. Start `left` at `i + 1` and `right` at the last index. While `left < right`,
   compute `total = nums[i] + nums[left] + nums[right]`.

| Total | Next move | Why it works |
| --- | --- | --- |
| Below zero | Move `left` right one step. | Even the largest available right value gives a sum below zero with this left value. |
| Above zero | Move `right` left one step. | Even the smallest available left value gives a sum above zero with this right value. |
| Zero | Save the triplet, skip repeated right values, then move both pointers inward. | With `i` fixed, each right value has exactly one possible left value that makes zero. |

### Why skipping duplicates on one side works

In `[-2, -2, 0, 0, 2, 2]`, fix the first `-2` and find `[-2, 0, 2]` at
indices `(0, 2, 5)`. Moving both pointers once would land on another
`0` and another `2`, giving the same triplet.

After saving the match, move `right` left while `left < right` and
`nums[right] === nums[right - 1]`. This takes `right` from index 5 to 4.
Then the usual `right--` and `left++` bring both pointers to index 3,
ending the search. Skipping the repeated `2` is enough because only a
`0` can complete the sum with `-2` and `2`.

Each search takes O(n) time because at least one pointer moves on every
iteration. There are at most n searches, so the overall time is O(n²).

## Run the tests

From the repository root, run

```sh
node --test Javascript/leets/threeSum/threeSum.js
```
