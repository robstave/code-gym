const { test } = require("node:test");
const assert = require("node:assert/strict");

// Group red (0), white (1), and blue (2) in that order.
// Modify nums in place without using the built-in sort function.
function sortColors(nums) {
  // sort in three zones

  len = nums.length;

  let right = len - 1;
  let left = 0;
  let i = 0;

  // 2 0 2 1 0 1
  // i l       r
  while (i <= right) {
    if (nums[i] == 0) {
      [nums[i], nums[left]] = [nums[left], nums[i]];
      left++;
      i++;
    } else if (nums[i] == 2) {
      [nums[i], nums[right]] = [nums[right], nums[i]];
      right--;
    } else {
      i++;
    }
  }
  console.log("--:", nums);
}

const cases = [
  { nums: [2, 0, 2, 1, 1, 0], expected: [0, 0, 1, 1, 2, 2] },
  { nums: [2, 0, 1], expected: [0, 1, 2] },
  { nums: [2, 1, 0], expected: [0, 1, 2] },
  { nums: [2, 2, 0, 0], expected: [0, 0, 2, 2] },
  { nums: [1, 0, 1, 0], expected: [0, 0, 1, 1] },
  { nums: [0, 1, 2], expected: [0, 1, 2] },
  { nums: [1, 1, 1], expected: [1, 1, 1] },
  { nums: [2], expected: [2] },
  { nums: [], expected: [] },
];

for (const { nums, expected } of cases) {
  test(`sortColors([${nums.join(", ")}])`, () => {
    sortColors(nums);
    assert.deepEqual(nums, expected);
  });
}
