const { isDeepStrictEqual } = require("node:util");

// Use do...while to count the digits in a nonnegative integer.
// Remove the last digit on each pass using integer division by 10.
// The number 0 has one digit.
const countDigits = number => {
  
  let count = 0

  do {
    count= count + 1
    number = Math.floor(number / 10)
  } while ( number > 0)



  return count
};

const cases = [
  { number: 0, expected: 1 },
  { number: 7, expected: 1 },
  { number: 100, expected: 3 },
  { number: 98765, expected: 5 },
];

for (const { number, expected } of cases) {
  const actual = countDigits(number);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { number, expected, actual });
  if (!passed) process.exitCode = 1;
}
