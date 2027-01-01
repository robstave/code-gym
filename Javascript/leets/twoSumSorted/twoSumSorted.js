const { test } = require("node:test");
const assert = require("node:assert/strict");

// Two Sum II — sorted input
// Given an array of integers sorted from smallest to largest and a target,
// find two distinct elements whose sum equals the target.
//
// Return their 1-based positions in increasing order. The first position is 1.
// Each input has exactly one solution. Duplicate values are allowed.
// Use two pointers, O(n) time and O(1) extra space. Leave the array unchanged.
//
// Example: [2, 7, 11, 15] with target 9 returns [1, 2] because 2 + 7 = 9.
function twoSumSorted(numbers, target) {
  const len = numbers.length;

  let left = 0;
  let right = len - 1;

  while (left < right) {
    let sum = numbers[left] + numbers[right];

    console.log(left+":"+right+"------:"+sum)
    if (sum == target) {
      return [left+1, right+1];
    }
    if (sum > target) {
      right--
      
    }
    if (sum < target) {
     left++;
    }
  }

  console.log("------fail")
  return [-1, -1];
}

const cases = [
  { numbers: [2, 7, 11, 15], target: 9, expected: [1, 2] },
  { numbers: [1, 3, 5, 9, 12], target: 13, expected: [1, 5] },
  { numbers: [1, 4, 7, 9, 15], target: 10, expected: [1, 4] },
  { numbers: [1, 3, 7, 10, 20], target: 17, expected: [3, 4] },
  { numbers: [-8, -2, 0, 5, 12], target: -3, expected: [1, 4] },
  { numbers: [-4, 0, 0, 7], target: 0, expected: [2, 3] },
  { numbers: [3, 3], target: 6, expected: [1, 2] },
];

for (const { numbers, target, expected } of cases) {
  test(`[${numbers.join(", ")}] with target ${target}`, () => {
    const original = numbers.slice();
    assert.deepEqual(twoSumSorted(numbers, target), expected);
    assert.deepEqual(numbers, original);
  });
}
