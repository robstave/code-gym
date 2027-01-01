const { isDeepStrictEqual } = require("node:util");

// Use for...of and destructure each order into price and quantity.
// Return the total cost of all orders. Each cost is price times quantity.
const totalCost = (orders) => {
  let cost = 0;

  for (let order of orders) {
    cost = cost + order.price * order.quantity;
  }
  return cost;
};

const cases = [
  {
    orders: [
      { price: 5, quantity: 3 },
      { price: 8, quantity: 2 },
    ],
    expected: 31,
  },
  { orders: [{ price: 7, quantity: 0 }], expected: 0 },
  { orders: [{ price: 4, quantity: 2 }], expected: 8 },
  { orders: [], expected: 0 },
];

for (const { orders, expected } of cases) {
  const actual = totalCost(orders);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { orders, expected, actual });
  if (!passed) process.exitCode = 1;
}
