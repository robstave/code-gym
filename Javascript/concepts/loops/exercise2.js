const { isDeepStrictEqual } = require("node:util");

// Use an index loop to find the first pair of equal neighbors.
// Return the index of the second item in that pair, or -1 if none match.
const firstRepeat = (values) => {
  let index = -1;
  let len = values.length;
  if (len > 1) {
    for (let i = 1; i <= values.length-1; i++) {
      if (values[i]==values[i-1]) {
        return i;
      }
    }
  }
  return index;
};
 

const cases = [
  { values: [4, 7, 7, 2, 2], expected: 2 },
  { values: [5, 5, 5], expected: 1 },
  { values: [4, 7, 4], expected: -1 },
  { values: [], expected: -1 },
  { values: [9], expected: -1 },
  { values: [0, 0], expected: 1 },
  { values: [1, 2], expected: -1 },
  { values: [3, 3, 4, 5, 5], expected: 1 },
  { values: [1, 2, 3, -4, -4], expected: 4 },
  { values: [8, 2, 8, 2, 8], expected: -1 },
  { values: [6, 3, 6, 6, 6], expected: 3 },
  { values: [1, 2, 3, 4, 5], expected: -1 },
];

for (const { values, expected } of cases) {
  const actual = firstRepeat(values);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { values, expected, actual });
  if (!passed) process.exitCode = 1;
}
