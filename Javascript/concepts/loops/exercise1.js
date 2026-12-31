const { isDeepStrictEqual } = require("node:util");

// Use for...of to add only the positive numbers. Return 0 if there are none.
const sumPositive = numbers => {
  let sum = 0;
  for ( const number of numbers) {
    if (number > 0 ){
      sum = sum + number
    }
  }
  return sum;
};

const cases = [
  { numbers: [4, -2, 0, 5], expected: 9 },
  { numbers: [-4, -2], expected: 0 },
  { numbers: [3, 3, 3], expected: 9 },
  { numbers: [], expected: 0 },
];

for (const { numbers, expected } of cases) {
  const actual = sumPositive(numbers);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { numbers, expected, actual });
  if (!passed) process.exitCode = 1;
}
