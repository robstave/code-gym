const { isDeepStrictEqual } = require("node:util");

// Use map to trim each username and convert it to lowercase.
// Use filter to remove names shorter than 3 characters after trimming.
// Use arrow callbacks and keep the remaining names in their original order.
const cleanUsernames = names => {
  return names.map(name => name.trim()).map(name => name.toLowerCase()).filter(name => name.length >=3)
};

const cases = [
  { names: ["  Sam ", "Jo", "LEE"], expected: ["sam", "lee"] },
  { names: ["  Al  ", "   ", ""], expected: [] },
  { names: ["Ada", " ADA "], expected: ["ada", "ada"] },
  { names: [], expected: [] },
];

for (const { names, expected } of cases) {
  const actual = cleanUsernames(names);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { names, expected, actual });
  if (!passed) process.exitCode = 1;
}
