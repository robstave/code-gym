const { isDeepStrictEqual } = require("node:util");

// Loop over Object.entries(stock) and unpack each product name and quantity.
// Return the names of products with zero stock in the order you encounter them.
const soldOut = stock => {
  let outOfStock = []
  for ( const [key, value] of Object.entries(stock)){

    if ( value == 0 ) {
      outOfStock.push(key)
    }
  }
  return outOfStock
};

const cases = [
  { stock: { apples: 0, pears: 5, plums: 0 }, expected: ["apples", "plums"] },
  { stock: { rice: 1, beans: 2 }, expected: [] },
  { stock: { tea: 0 }, expected: ["tea"] },
  { stock: {}, expected: [] },
];

for (const { stock, expected } of cases) {
  const actual = soldOut(stock);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { stock, expected, actual });
  if (!passed) process.exitCode = 1;
}
