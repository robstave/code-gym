const { isDeepStrictEqual } = require("node:util");

// Return the price after applying a percentage discount.
// A percent of 25 means 25% off. Assume a nonnegative price and 0 to 100 percent.
// Use an arrow function with a block and an explicit return.
const discountedPrice = (price, percent) =>     Math.max(price - price*percent*0.01, 0)
 

const cases = [
  { price: 80, percent: 25, expected: 60 },
  { price: 45, percent: 0, expected: 45 },
  { price: 30, percent: 100, expected: 0 },
  { price: 15, percent: 10, expected: 13.5 },
];

for (const { price, percent, expected } of cases) {
  const actual = discountedPrice(price, percent);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { price, percent, expected, actual });
  if (!passed) process.exitCode = 1;
}
