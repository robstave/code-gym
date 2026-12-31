const prices = [12, 5, 10, 3];

// Start with an ordinary filter. The limit is fixed at 10.
const affordable = prices.filter(price => price <= 10);
console.log("Fixed limit:", affordable); // [5, 10, 3]

// Now let the caller choose the limit.
const makePriceFilter = maxPrice => {
  // This function can still read maxPrice when we call it later.
  const filterPrices = prices => {
    return prices.filter(price => price <= maxPrice);
  };

  return filterPrices;
};

// Step 1: Choose a limit. Each call gives us a function.
const upTo10 = makePriceFilter(10);
const upTo5 = makePriceFilter(5);
console.log("What did we get back?", typeof upTo10); // function

// Step 2: Give each function the same list of prices.
console.log("Up to 10:", upTo10(prices)); // [5, 10, 3]
console.log("Up to 5:", upTo5(prices));   // [5, 3]

// Reuse the first function with a different list. It still remembers 10.
console.log("New list:", upTo10([8, 15, 10])); // [8, 10]
