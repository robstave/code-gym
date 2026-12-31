const { isDeepStrictEqual } = require("node:util");

// Use filter with an arrow callback to keep values between min and max.
// Include both endpoints. Preserve the original order and duplicates.
const inRange = (numbers, min, max) => { 
  return numbers.filter(number => number >=min).filter(number => number <= max)
};

const cases = [
  { numbers: [8, 2, 5, 1, 7], min: 2, max: 7, expected: [2, 5, 7] },
  { numbers: [-4, -1, 0, 3], min: -2, max: 0, expected: [-1, 0] },
  { numbers: [3, 2, 3], min: 3, max: 3, expected: [3, 3] },
  { numbers: [1, 2], min: 5, max: 10, expected: [] },
];

for (const { numbers, min, max, expected } of cases) {
  const actual = inRange(numbers, min, max);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { numbers, min, max, expected, actual });
  if (!passed) process.exitCode = 1;
}
