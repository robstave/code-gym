const { isDeepStrictEqual } = require("node:util");

// Use reduce with an arrow callback to calculate the cart total in cents.
// Each item contributes its price in cents multiplied by its quantity.
// An empty cart should return 0.
const cartTotal = items => {


  return items.reduce((sum,item) => { return item.priceCents * item.quantity + sum},0)
};

const cases = [
  {
    items: [{ priceCents: 250, quantity: 2 }, { priceCents: 125, quantity: 3 }],
    expected: 875,
  },
  { items: [{ priceCents: 99, quantity: 1 }], expected: 99 },
  { items: [{ priceCents: 500, quantity: 0 }], expected: 0 },
  { items: [], expected: 0 },
];

for (const { items, expected } of cases) {
  const actual = cartTotal(items);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { items, expected, actual });
  if (!passed) process.exitCode = 1;
}
