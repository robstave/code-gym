const numbers = [2, 4, 6];

// Step 1: Choose how much to multiply each number by.
const makeMultiplier = factor => {
  const multiplyAll = values => {
    return values.map(value => value * factor);
  };

  return multiplyAll;
};

const doubleAll = makeMultiplier(2);
const tripleAll = makeMultiplier(3);

// Step 2: Give each function a list.
// doubleAll uses factor = 2, so 2 * 2, 4 * 2, and 6 * 2 become 4, 8, and 12.
console.log("Doubled:", doubleAll(numbers)); // [4, 8, 12]
console.log("Tripled:", tripleAll(numbers)); // [6, 12, 18]

// Try changing the factor and predict the result before running the file.
const multiplyByFive = makeMultiplier(5);
console.log("Times five:", multiplyByFive([1, 3])); // [5, 15]
