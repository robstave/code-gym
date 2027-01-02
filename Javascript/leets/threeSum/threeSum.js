const { test } = require("node:test");
const assert = require("node:assert/strict");

// Return all unique triplets of values that sum to zero.
// Use three distinct indices, sorting and two pointers. Aim for O(n²) time.
// See threeSum.md for examples and constraints.
function threeSum(nums) {
  let results = [];

  // sort first so you can do two pointer on the remaining so that 
  // num[i] + num[l] + num[r] is zero
  // note...you gotta sort this way or you have string sorting1
  nums = nums.sort((a, b) => {
    return a - b;
  });

  // id say look it up again.  there are a lot of
  // edge cases to prevent the dupes

  for (let i = 0; i <= nums.length - 3; i++) {
    if (nums[i] > 0) {
      break;
    }
    if (i > 0 && nums[i] == nums[i - 1]) {
      continue;
    }
    let left = i + 1;
    let right = nums.length - 1;

    while (left < right) {
      let positive = nums[left] + nums[right];

      total = positive + nums[i];
      if (total == 0) {
        const ans = [nums[i], nums[left], nums[right]];

        results.push(ans);
        // 4. Skip duplicate values for the second and third elements
        while (left < right && nums[right] === nums[right - 1]) {
          right--;
        }

        // move both pointers
        right--;
        left++;
      }

      if (total > 0) {
        right--;
      } else if (total < 0) {
        left++;
      }
    }
  }
  return results;
  //
}

const cases = [
  {
    nums: [-1, 0, 1, 2, -1, -4],
    expected: [
      [-1, -1, 2],
      [-1, 0, 1],
    ],
  },
  { nums: [0, 0, 0, 0], expected: [[0, 0, 0]] },
  { nums: [-2, -2, 0, 0, 2, 2], expected: [[-2, 0, 2]] },
  { nums: [4, -2, -2], expected: [[-2, -2, 4]] },
  {
    nums: [10, -3, 2, -10, 1, 0],
    expected: [
      [-10, 0, 10],
      [-3, 1, 2],
    ],
  },
  { nums: [0, 1, 1], expected: [] },
  { nums: [-1, 0, 2], expected: [] },
  { nums: [-2, 1], expected: [] },
  { nums: [], expected: [] },
];

// Compare by value regardless of order, keeping duplicates visible.
function normalize(triplets) {
  return triplets.map((triplet) => [...triplet].sort((a, b) => a - b)).sort();
}

for (const { nums, expected } of cases) {
  test(`threeSum([${nums.join(", ")}])`, () => {
    const actual = threeSum(nums);
    assert.ok(Array.isArray(actual), "Return an array of triplets");
    assert.deepEqual(normalize(actual), normalize(expected));
  });
}
