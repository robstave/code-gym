const { test } = require("node:test");
const assert = require("node:assert/strict");

// Count triples of distinct indices that form a triangle.
// Each pair of lengths must sum to more than the third length.
// Use sorting and two pointers. Aim for O(n²) time.
function triangleNumber(nums) {
  nums = nums.sort((a, b) => a - b);
  // console.log(nums);
  let len = nums.length;

  let count = 0;
  for (let i = len - 1; i >= 2; i--) {
    //console.log("loop:" + i);

    // check pairs.
    // 2, 2, 3, 4
    // l     r, i
    // if l+r>i then all pairs count

    let left = 0;
    let right = i - 1;
    while (left < right) {
      if (nums[left] + nums[right] > nums[i]) {
        count = count + right - left;
        // console.log("---:", count);
        right--;
      } else {
        left++;
      }
    }
  }
  return count;
}

const cases = [
  { nums: [2, 2, 3, 4], expected: 3 },
  { nums: [4, 2, 3, 4], expected: 4 },
  { nums: [5, 5, 5, 5], expected: 4 },
  { nums: [1, 2, 3], expected: 0 },
  { nums: [0, 3, 4, 5], expected: 1 },
  { nums: [0, 0, 0], expected: 0 },
  { nums: [1, 2, 3, 4, 5], expected: 3 },
  { nums: [2, 2], expected: 0 },
  { nums: [], expected: 0 },
];

for (const { nums, expected } of cases) {
  test(`triangleNumber([${nums.join(", ")}])`, () => {
    assert.equal(triangleNumber(nums), expected);
  });
}
