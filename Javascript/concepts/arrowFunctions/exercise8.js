const { isDeepStrictEqual } = require("node:util");

// Return an arrow function that accepts an array of prices.
// The returned function should remember maxPrice and use filter to
// keep prices at or below that limit, in their original order.
const makePriceFilter = maxPrice => {
  return prices => {
    return prices.filter( price => price <= maxPrice);
  };
};

const cases = [
  { maxPrice: 10, prices: [12, 5, 10, 3], expected: [5, 10, 3] },
  { maxPrice: 5, prices: [12, 5, 10, 3], expected: [5, 3] },
  { maxPrice: 0, prices: [1, 0, 2], expected: [0] },
  { maxPrice: 20, prices: [], expected: [] },
];

// Create all the filters before calling them to check that each keeps its own limit.
const filters = cases.map(({ maxPrice }) => makePriceFilter(maxPrice));


// examples

const underOrEqualTo10 = makePriceFilter(10);
const underOrEqualTo5 = makePriceFilter(5);

const prices = [12, 5, 10, 3];
console.log(underOrEqualTo10(prices)); // [5, 10, 3]
console.log(underOrEqualTo5(prices));  // [5, 3]

//-----------

for (const [index, { maxPrice, prices, expected }] of cases.entries()) {
  const filterPrices = filters[index];
  const actual = typeof filterPrices === "function" ? filterPrices(prices) : undefined;
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { maxPrice, prices, expected, actual });
  if (!passed) process.exitCode = 1;
}
